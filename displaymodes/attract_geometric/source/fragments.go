package source

// PseudocodePool contains the 48 pseudocode text snippets used for fragments.
var PseudocodePool = []string{
	"if (signal.ready())",
	"await decrypt(key)",
	"for i in range(n)",
	"buffer.flush()",
	"return hash(data)",
	"while !complete",
	"socket.connect()",
	"yield next()",
	"mutex.lock()",
	"chan <- payload",
	"defer close(conn)",
	"select { case <-",
	"go func() {",
	"async fn process()",
	"match result {",
	"loop { recv() }",
	"try! decode(stream)",
	"let cipher = new()",
	"pub fn verify(sig)",
	"impl Trait for Node",
	"spawn(|| task())",
	"pipe(filter, map)",
	"reduce(acc, val)",
	"emit(event, data)",
	"subscribe(topic)",
	"publish(channel)",
	"query.execute()",
	"index.rebuild()",
	"cache.invalidate()",
	"merkle.verify(root)",
	"consensus.propose()",
	"validate(block)",
	"broadcast(peers)",
	"replicate(shard)",
	"compress(frame)",
	"encrypt(payload)",
	"authenticate(token)",
	"authorize(scope)",
	"serialize(struct)",
	"deserialize(bytes)",
	"allocate(pages)",
	"gc.collect()",
	"interrupt(handler)",
	"syscall(trap)",
	"mmap(addr, len)",
	"futex.wait()",
	"epoll.add(fd)",
	"io_uring.submit()",
}

// ComputeFragmentOpacity returns the current opacity for a fragment at the given time.
// Returns -1 when the fragment has expired (elapsed >= total duration).
func ComputeFragmentOpacity(f ActiveFragment, time float64) float64 {
	elapsed := time - f.StartTime
	if elapsed < 0 {
		return 0
	}

	totalDuration := f.FadeInDuration + f.HoldDuration + f.FadeOutDuration
	if elapsed >= totalDuration {
		return -1
	}

	// Fade-in phase.
	if elapsed < f.FadeInDuration {
		return f.PeakOpacity * (elapsed / f.FadeInDuration)
	}

	// Hold phase.
	if elapsed < f.FadeInDuration+f.HoldDuration {
		return f.PeakOpacity
	}

	// Fade-out phase.
	fadeOutElapsed := elapsed - f.FadeInDuration - f.HoldDuration
	return f.PeakOpacity * (1 - fadeOutElapsed/f.FadeOutDuration)
}
