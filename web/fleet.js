// The fleet is deliberately separate from the local action / job index.
(function () {
  'use strict';
  const { $, esc, t, clock, fmtDur } = RW;
  let hosts = [], current = '', repo = '', issue = '', next = 0, pending = false;
  const key = (h,r) => JSON.stringify([h.name,r.repo,r.name]);
  const root = () => $('#v-fleet');
  const time = ms => clock(ms).slice(0,5);
  const span = (j, at) => fmtDur(Math.max(0, ((t(j.end)||at)-t(j.started))/1000));
  function lane(h,r) {
    const at = t(h.at), x = v => Math.max(0,Math.min(100,100+(v-at)/54000));
    const bars = (r.jobs||[]).map(j => {
      const l=x(t(j.started)),w=x(t(j.end)||at)-l;
      return w>0 ? '<i class="fl-'+RW.cls(j.result)+'" style="left:'+l+'%;width:'+w+'%" title="'+esc(j.name+' · '+j.result+' · '+span(j,at))+'"></i>' : '';
    }).join('');
    const state=h.stale?'Stale':r.state;
    const placement=h.local?'This PC · '+r.kind:r.kind;
    return '<button class="fl-row" data-run="'+esc(key(h,r))+'" aria-pressed="'+(current===key(h,r))+'"><span><strong>'+esc(r.name)+'</strong><small>'+esc(r.repo)+'</small><small>'+esc(placement)+'</small></span><span class="fl-track">'+bars+'</span><span class="fl-state fl-'+RW.cls(state)+'">'+esc(state)+(r.signal&&!h.stale?'<small class="fl-signal">'+esc(r.signal)+'</small>':'')+'</span></button>';
  }
  function detail(h,r) {
    const at=t(h.at);
    const jobs=(r.jobs||[]).slice().sort((a,b)=>t(b.started)-t(a.started)).map(j=>{
      const open=h.local&&j.id&&RW.jobs.has(RW.jobKey({repo:r.repo,id:j.id}));
      const tag=open?'button':'div';
      return '<'+tag+' class="fl-job"'+(open?' data-open="'+esc(RW.jobKey({repo:r.repo,id:j.id}))+'"':'')+'><span><b>'+esc(j.name)+'</b><small>'+esc(j.step||time(t(j.started)))+(j.usual?' · usual '+fmtDur(j.usual):'')+'</small></span><span class="fl-'+RW.cls(j.result)+'">'+esc(j.result)+'<small>'+span(j,at)+'</small></span></'+tag+'>';
    }).join('');
    return '<aside class="fl-panel"><small>'+esc(h.name)+' / '+esc(r.kind)+'</small><h3>'+esc(r.name)+'</h3><small>'+esc(r.repo)+'</small>'+
      (h.stale?'<p class="fl-signal">Last known data · '+esc(new Date(at).toLocaleString())+'</p>':r.signal?'<p class="fl-signal"><b>'+esc(r.signal)+'</b><br>'+esc(r.advice)+'</p>':'')+
      '<h4>Recent jobs</h4>'+(jobs||'<small>No recorded jobs in this window.</small>')+'</aside>';
  }
  function draw(){
    const el=root();
    if(el.classList.contains('hide'))return;
    const eligible=r=>!repo||r.repo.toLowerCase()===repo.toLowerCase();
    const repos=[...new Set(hosts.flatMap(h=>(h.runners||[]).map(r=>r.repo)).filter(Boolean))].sort();
    if(repo&&!repos.includes(repo))repos.push(repo);
    const rows=hosts.flatMap(h=>(h.runners||[]).filter(eligible).map(r=>[h,r]));
    let focus=rows.find(([h,r])=>current===key(h,r))||rows.find(([h,r])=>!h.stale&&r.signal)||rows.find(([h,r])=>!h.stale&&r.state==='Running')||rows[0];
    if(focus)current=key(...focus);
    const available=rows.filter(([h])=>!h.stale);
    const total=available.length+' detected · '+available.filter(([,r])=>r.state==='Running').length+' running · '+available.filter(([,r])=>r.state==='Idle').length+' idle';
    const content=hosts.map(h=>{
      const at=t(h.at),rs=(h.runners||[]).filter(eligible);
      if(!rs.length&&!h.stale&&!h.degraded&&repo)return '';
      return '<article class="fl-panel"><div class="fl-head"><b>'+esc(h.name)+'</b><small>'+(h.stale?'Unreachable · last known':h.degraded?'Partial data':rs.length+' detected')+' · '+(at?time(at):'no reading')+'</small></div>'+
        (rs.length?'<div class="fl-row fl-axis"><span>Runner</span><span>−90 min <span>−45</span> '+time(at)+'</span><span>Status</span></div>'+rs.map(r=>lane(h,r)).join(''):'<small>No runner data</small>')+'</article>';
    }).join('');
    const focused=el.contains(document.activeElement)?document.activeElement:null;
    const id=focused?.dataset.run;
    RW.setHTML(el,'<div class="fl-head"><h2>Runner fleet</h2><select aria-label="Filter fleet by repository"><option value="">All repositories</option>'+repos.map(v=>'<option '+(v===repo?'selected ':'')+'value="'+esc(v)+'">'+esc(v)+'</option>').join('')+'</select></div>'+
      '<p class="sub">'+esc(total)+' · Last 90 minutes · <span class="fl-success">Passed</span> / <span class="fl-failure">Failed</span> / Canceled / <span class="fl-running">Running</span></p>'+
      (issue?'<p role="alert" class="fl-signal">'+esc(issue)+'</p>':'')+
      '<div class="fl-grid"><div>'+(content||(!hosts.length?'Reading runner data…':'No matching runners.'))+'</div>'+(focus?detail(...focus):'')+'</div>'+
      '<details class="fl-help"><summary>Connect another machine or a Timon hub</summary><p>Add a peers entry to Runwatch’s config.json and restart Runwatch. Each number is a local port. For another PC use a trusted SSH tunnel to its dashboard.</p><code>"peers": {"Timon": 4300, "Second PC": 7880}</code><p>Only the local computer can open logs and control jobs. A disconnected peer retains its last reading.</p></details>');
    if(id)Array.from(el.querySelectorAll('[data-run]')).find(b=>b.dataset.run===id)?.focus({preventScroll:true});
    if(focused?.tagName==='SELECT')el.querySelector('select').focus({preventScroll:true});
  }
  async function render(){
    if(pending||Date.now()<next)return;
    pending=true;
    try {
      const res=await fetch('/api/fleet',{cache:'no-store',signal:AbortSignal.timeout(6000)});
      if(!res.ok)throw Error('Fleet read failed ('+res.status+')');
      hosts=await res.json();
      issue='';
    } catch(e) {
      issue='Fleet unavailable. '+e.message;
      hosts.forEach(h=>h.stale=true);
    } finally {pending=false;next=Date.now()+5000;draw()}
  }
  root().addEventListener('change',e=>{if(e.target.matches('select'))location.hash=e.target.value?'fleet='+encodeURIComponent(e.target.value):'fleet'});
  root().addEventListener('click',e=>{const b=e.target.closest('[data-run]');if(!b)return;current=b.dataset.run;draw();if(innerWidth<1100)root().querySelector('aside')?.scrollIntoView({block:'nearest'})});
  RW.fleet={render,leave(){next=0},filter(value){repo=value;current='';next=0;draw()}};
})();
