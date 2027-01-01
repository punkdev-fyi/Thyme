package desktop

import (
	"errors"
	"fmt"
)

// LoginItem is what Open at Login asks of macOS, kept apart from the calls
// themselves so that what Thyme does about a refusal is tested on every host.
type LoginItem interface {
	Register() error
	Unregister() error
	// NeedsApproval reports whether only the person can let the item run.
	NeedsApproval() bool
	// OpenApproval opens the system page where they can.
	OpenApproval()
}

// ChangeLoginItem turns Open at Login on or off. Registering fails when the
// person has refused the item before (SMAppService.h), which is when they most
// need the approval page, so that is asked before the failure is believed.
func ChangeLoginItem(item LoginItem, change StartupChange) error {
	if change.Origin == "" {
		return errors.New("a startup change must say which surface asked for it")
	}
	if !change.Enable {
		if unregisterError := item.Unregister(); unregisterError != nil {
			return fmt.Errorf("unregistering the login item: %w", unregisterError)
		}
		return nil
	}
	registerError := item.Register()
	if item.NeedsApproval() {
		item.OpenApproval()
		return nil
	}
	if registerError != nil {
		return fmt.Errorf("registering the login item: %w", registerError)
	}
	return nil
}
