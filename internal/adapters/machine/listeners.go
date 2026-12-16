package machine

import (
	"context"
	"encoding/json"
	"fmt"
	"runtime"
	"slices"
	"sync"
	"time"

	"runwatch/internal/adapters/execx"
)

type listener struct {
	Dir string
	PID int
}

// Only local absolute paths. Never read task arguments or the listener's command line.
const queryListeners = `
$ErrorActionPreference='Stop'
[Console]::OutputEncoding=[System.Text.UTF8Encoding]::new($false)
$rows=@(
 foreach($p in @(Get-Process -Name Runner.Listener -ErrorAction SilentlyContinue)){
   if($p.Path -match '^[A-Za-z]:\\.+\\bin\\Runner\.Listener\.exe$'){
      @{Dir=[IO.Path]::GetDirectoryName([IO.Path]::GetDirectoryName($p.Path));PID=$p.Id}
   }
 }
 foreach($t in Get-ScheduledTask){
   if ($t.State -eq 'Disabled') { continue }
   foreach($a in $t.Actions){
     $d=$a.WorkingDirectory
     if($d -match '^[A-Za-z]:\\' -and [IO.File]::Exists([IO.Path]::Combine($d,'.runner'))){@{Dir=$d;PID=0}}
   }
 }
)
ConvertTo-Json -InputObject $rows -Compress
`

// EnableListeners is opt-in at construction so demos and tests never inspect the host.
func (m *Machine) EnableListeners() {
	if runtime.GOOS == "windows" {
		m.Listeners = cachedListeners(func(ctx context.Context) ([]byte, error) {
			ctx, cancel := context.WithTimeout(ctx, 8*time.Second)
			defer cancel()
			return execx.Run(ctx, "", nil, "powershell.exe", "-NoProfile", "-NonInteractive", "-Command", queryListeners)
		}, 30*time.Second)
	}
}
func cachedListeners(read func(context.Context) ([]byte, error), ttl time.Duration) func(context.Context) ([]listener, error) {
	var mu sync.Mutex
	var next time.Time
	var last []listener
	var problem error
	return func(ctx context.Context) ([]listener, error) {
		mu.Lock()
		defer mu.Unlock()
		if time.Now().Before(next) {
			return last, problem
		}
		var rows []listener
		raw, err := read(ctx)
		if err == nil {
			err = json.Unmarshal(raw, &rows)
		}
		next = time.Now().Add(ttl)
		problem = nil
		if err != nil {
			problem = fmt.Errorf("discover runner listeners: %w", err)
			// Older readers may still be resolving folders from the last sample.
			last = slices.Clone(last)
			for i := range last {
				last[i].PID = 0
			}
		} else {
			last = rows
		}
		return last, problem
	}
}
