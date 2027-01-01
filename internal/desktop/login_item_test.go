package desktop

import (
	"errors"
	"testing"
)

type fakeLoginItem struct {
	registerError, unregisterError error
	needsApproval                  bool
	registers, unregisters, opens  int
}

func (item *fakeLoginItem) Register() error {
	item.registers++
	return item.registerError
}
func (item *fakeLoginItem) Unregister() error {
	item.unregisters++
	return item.unregisterError
}
func (item *fakeLoginItem) NeedsApproval() bool { return item.needsApproval }
func (item *fakeLoginItem) OpenApproval()       { item.opens++ }

// Specification 8. Apple's header says registering returns an error when the
// person has refused the item before, which is when they most need the page.
func TestChangeLoginItem_OpensTheApprovalPageWheneverApprovalIsNeeded(t *testing.T) {
	refused := errors.New("refused")
	testCases := []struct {
		name          string
		item          fakeLoginItem
		enable        bool
		expectedOpens int
		expectError   bool
	}{
		{name: "registered and approved", enable: true},
		{name: "registered, awaiting approval", item: fakeLoginItem{needsApproval: true}, enable: true, expectedOpens: 1},
		{name: "refused before", item: fakeLoginItem{registerError: refused, needsApproval: true}, enable: true, expectedOpens: 1},
		{name: "failed for another reason", item: fakeLoginItem{registerError: refused}, enable: true, expectError: true},
		{name: "turned off", enable: false},
		{name: "turning off failed", item: fakeLoginItem{unregisterError: refused, needsApproval: true}, enable: false, expectError: true},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			changeError := ChangeLoginItem(&testCase.item, StartupChange{Enable: testCase.enable, Origin: OriginTrayMenu})

			if (changeError != nil) != testCase.expectError {
				t.Errorf("expected an error: %v, got %v", testCase.expectError, changeError)
			}
			if testCase.item.opens != testCase.expectedOpens {
				t.Errorf("expected the page opened %d times, got %d", testCase.expectedOpens, testCase.item.opens)
			}
			if registered := testCase.item.registers == 1; registered != testCase.enable || testCase.item.registers+testCase.item.unregisters != 1 {
				t.Errorf("expected one request for enable %v, got %+v", testCase.enable, testCase.item)
			}
		})
	}
}

func TestChangeLoginItem_RequiresAnOrigin(t *testing.T) {
	item := &fakeLoginItem{}

	if changeError := ChangeLoginItem(item, StartupChange{Enable: true}); changeError == nil || item.registers != 0 {
		t.Error("expected a change without an origin refused before anything happens")
	}
}
