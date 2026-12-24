package input

import "sync"

// Merge forwards the edges of every source onto one channel, which is closed
// once every source has closed or done is closed. A source that closes early
// does not end the others.
func Merge(done <-chan struct{}, sources ...<-chan Edge) <-chan Edge {
	out := make(chan Edge, 32)
	var wg sync.WaitGroup
	for _, src := range sources {
		if src == nil {
			continue
		}
		wg.Add(1)
		go func() {
			defer wg.Done()
			for {
				select {
				case <-done:
					return
				case e, ok := <-src:
					if !ok {
						return
					}
					select {
					case out <- e:
					case <-done:
						return
					}
				}
			}
		}()
	}
	go func() {
		wg.Wait()
		close(out)
	}()
	return out
}
