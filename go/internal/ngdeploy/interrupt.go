package ngdeploy

import (
	"os"
	"os/signal"
	"slices"
	"syscall"
	"time"
)

// signalSettle is the longest a command the signal ended is waited out for the same signal to reach the watch.
const signalSettle = 2 * time.Second

// hupIgnored is set for a run started with SIGHUP ignored (nohup). It is read at start: after a Notify and a
// Stop, signal.Ignored says no although the signal is ignored again.
var hupIgnored = signal.Ignored(syscall.SIGHUP)

// endingSignals are the signals a run catches to put things back before it ends: SIGINT, SIGTERM and, unless the
// run was started with it ignored, SIGHUP (the terminal is closed).
func endingSignals() []os.Signal {
	signals := []os.Signal{syscall.SIGINT, syscall.SIGTERM}
	if !hupIgnored {
		signals = append(signals, syscall.SIGHUP)
	}
	return signals
}

// interrupts watches for the endingSignals: the copy has a watch of its own while it runs, and the deploy
// one from the move aside in <NIAGARA_HOME>/modules on (home.go). Before that the deploy keeps the default:
// the signal ends it, and nothing was touched yet.
type interrupts struct {
	arrive chan os.Signal
	got    syscall.Signal // the first one caught; 0 for none
}

// watchInterrupts starts the watch; stop ends it.
func watchInterrupts() *interrupts {
	w := &interrupts{arrive: make(chan os.Signal, 1)}
	signal.Notify(w.arrive, endingSignals()...)
	return w
}

func (w *interrupts) stop() { signal.Stop(w.arrive) }

// caught reports whether a signal arrived since the watch started. The copy asks between two steps: a
// step is one rename, so the signal waits for no more than that (or for the cp of one jar).
func (w *interrupts) caught() bool {
	if w.got == 0 {
		select {
		case sig := <-w.arrive:
			w.got, _ = sig.(syscall.Signal)
		default:
		}
	}
	return w.got != 0
}

// settle is for a command that ended with 128 + one of the endingSignals (gradle ended by the signal, or by its own handler
// of it): the kernel hands the signal to this process and to the command together, and the runtime passes it on to
// the watch through a goroutine of its own, so the command can be seen to end before the watch has the signal and
// caught would say no. settle waits for it, for no more than signalSettle: a command that ends this way on its own
// costs that wait and nothing else. It does nothing for another code, before the watch exists, or once the signal
// is known.
func (w *interrupts) settle(code int) {
	bySignal := func(s os.Signal) bool { return code == signalBase+int(s.(syscall.Signal)) }
	if w == nil || w.got != 0 || !slices.ContainsFunc(endingSignals(), bySignal) {
		return
	}
	select {
	case sig := <-w.arrive:
		w.got, _ = sig.(syscall.Signal)
	case <-time.After(signalSettle):
	}
}

// name is SIGINT, SIGTERM or SIGHUP; exitCode is what a shell reports for a command the signal ended.
func (w *interrupts) name() string  { return signalNames[w.got] }
func (w *interrupts) exitCode() int { return signalBase + int(w.got) }
