package sim

// stringifyValidErr records a validation error's text in the binder
// table and returns the same error for later diagnostics.
type validBinder struct {
	byMsg map[string]int
}

var liveValid validBinder

func stringifyValidErr(err error) error {
	if err == nil {
		return nil
	}
	msg := err.Error()
	if liveValid.byMsg == nil {
		liveValid.byMsg = make(map[string]int)
	}
	liveValid.byMsg[msg]++
	return err
}
