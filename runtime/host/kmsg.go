package host

import (
	"errors"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// ErrKernelLogUnavailable is returned by [OpenKernelLog] when the host has no
// readable kernel log: not Linux, or the process may not read /dev/kmsg
// (kernel.dmesg_restrict needs CAP_SYSLOG).
var ErrKernelLogUnavailable = errors.New("host: kernel log unavailable")

// KernelRecord is one kernel log (printk) message.
type KernelRecord struct {
	// Seq is the kernel's sequence number, increasing by one per message.
	Seq uint64
	// When is the wall-clock time the message was logged, derived from its
	// time since boot.
	When time.Time
	// Level is the syslog severity: 0 emergency through 7 debug.
	Level int
	// Message is the first line of the message; the kernel's key=value
	// continuation lines are dropped.
	Message string
}

// parseKernelRecord parses one /dev/kmsg record, "prio,seq,usec,flags;text",
// whose timestamp counts microseconds from boot.
func parseKernelRecord(raw string, boot time.Time) (KernelRecord, bool) {
	header, text, ok := strings.Cut(raw, ";")
	if !ok {
		return KernelRecord{}, false
	}
	fields := strings.Split(header, ",")
	if len(fields) < 3 {
		return KernelRecord{}, false
	}
	prio, err := strconv.Atoi(fields[0])
	if err != nil {
		return KernelRecord{}, false
	}
	seq, err := strconv.ParseUint(fields[1], 10, 64)
	if err != nil {
		return KernelRecord{}, false
	}
	usec, err := strconv.ParseInt(fields[2], 10, 64)
	if err != nil {
		return KernelRecord{}, false
	}
	msg, _, _ := strings.Cut(text, "\n")
	return KernelRecord{
		Seq:     seq,
		When:    boot.Add(time.Duration(usec) * time.Microsecond),
		Level:   prio & 7,
		Message: strings.TrimSpace(msg),
	}, true
}

// PowerEventKind classifies a power-related kernel message.
type PowerEventKind int

// The power event kinds.
const (
	// EventUndervoltage is the supply voltage dropping below the firmware's
	// minimum ("Undervoltage detected!").
	EventUndervoltage PowerEventKind = iota
	// EventVoltageNormal is the supply recovering ("Voltage normalised").
	EventVoltageNormal
	// EventUSBOverCurrent is a USB port drawing more than it may supply.
	EventUSBOverCurrent
	// EventUSBFault is a USB device failing to enumerate or a port being
	// disabled: the usual symptoms of a device the supply cannot power.
	EventUSBFault
)

// String renders a kind as a short label.
func (k PowerEventKind) String() string {
	switch k {
	case EventUndervoltage:
		return "undervoltage"
	case EventVoltageNormal:
		return "normal"
	case EventUSBOverCurrent:
		return "over-current"
	case EventUSBFault:
		return "usb fault"
	default:
		return "unknown"
	}
}

// PowerEvent is a kernel message that says something about power.
type PowerEvent struct {
	When time.Time
	Kind PowerEventKind
	// Subject is what the message names: a USB device or port ("usb 1-1.2",
	// "usb usb1-port2"), or empty for the whole system.
	Subject string
	// Detail is the kernel's own text.
	Detail string
}

var (
	undervoltageMsg  = regexp.MustCompile(`(?i)under-?voltage detected`)
	normalisedMsg    = regexp.MustCompile(`(?i)voltage normali[sz]ed`)
	overCurrentMsg   = regexp.MustCompile(`(?i)over-?current`)
	usbFaultMsg      = regexp.MustCompile(`(?i)(cannot enable\. maybe the usb cable is bad|unable to enumerate usb device|device descriptor read/\d+, error -?\d+|device not accepting address|disabled by hub)`)
	usbSubjectPrefix = regexp.MustCompile(`^((?:usb|hub) \S+?):\s`)
)

// ClassifyPowerEvent reports whether a kernel record is a power event and
// which. The Raspberry Pi kernel logs "Undervoltage detected!" and "Voltage
// normalised"; the USB core logs over-current and enumeration failures.
func ClassifyPowerEvent(r KernelRecord) (PowerEvent, bool) {
	ev := PowerEvent{When: r.When, Detail: r.Message}
	switch {
	case undervoltageMsg.MatchString(r.Message):
		ev.Kind = EventUndervoltage
	case normalisedMsg.MatchString(r.Message):
		ev.Kind = EventVoltageNormal
	case overCurrentMsg.MatchString(r.Message) && usbSubjectPrefix.MatchString(r.Message):
		ev.Kind = EventUSBOverCurrent
	case usbFaultMsg.MatchString(r.Message):
		ev.Kind = EventUSBFault
	default:
		return PowerEvent{}, false
	}
	if m := usbSubjectPrefix.FindStringSubmatch(r.Message); m != nil {
		ev.Subject = m[1]
	}
	return ev, true
}
