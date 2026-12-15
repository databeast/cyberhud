package cyberhudd

import (
	"log"
	"net/http"
	"net/http/pprof"
	"runtime"
)

// startPprof serves the Go runtime profiles (net/http/pprof) on addr, on a
// dedicated mux so nothing else is exposed. It also turns on mutex and block
// profiling, which are off by default, so lock contention and stalls show up.
// An empty addr leaves profiling off.
func startPprof(addr string) {
	if addr == "" {
		return
	}
	runtime.SetMutexProfileFraction(5)
	runtime.SetBlockProfileRate(1_000_000) // sample blocking events of ~1ms and up

	mux := http.NewServeMux()
	mux.HandleFunc("/debug/pprof/", pprof.Index)
	mux.HandleFunc("/debug/pprof/cmdline", pprof.Cmdline)
	mux.HandleFunc("/debug/pprof/profile", pprof.Profile)
	mux.HandleFunc("/debug/pprof/symbol", pprof.Symbol)
	mux.HandleFunc("/debug/pprof/trace", pprof.Trace)

	go func() {
		log.Printf("pprof: serving on http://%s/debug/pprof/", addr)
		if err := http.ListenAndServe(addr, mux); err != nil {
			log.Printf("pprof: %v", err)
		}
	}()
}
