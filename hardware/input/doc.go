// Package input reads the physical controls a panel's hardware supplies and
// recognises gestures on them.
//
// A panel declares its inputs ([Input]): an ID from the shared vocabulary
// ([Up], [Down], [OK], [But1], ...), a label for a human, and the GPIO pin.
// The [Poller] samples the pins, which debounces them, and reports each
// change as an [Edge]. The [Recognizer] turns edges into gestures ([Press],
// [LongPress], [DoublePress]), waiting to tell them apart only on inputs
// where more than one is bound.
//
// The package knows nothing of what an input does. Binding a gesture to an
// action is runtime/inputbindings' job.
package input
