package presets

import (
	"testing"

	"github.com/qor5/admin/v3/presets/actions"
)

type disableDefaultEventsModel struct{ ID uint }

func TestDisableDefaultEventFuncsRejectsUnknownIDs(t *testing.T) {
	mb := New().Model(&disableDefaultEventsModel{})
	mb.DisableDefaultEventFuncs(actions.New, actions.Edit, actions.Validate, actions.Update, actions.DoDelete)
	for _, id := range []string{actions.New, actions.Edit, actions.Validate, actions.Update, actions.DoDelete} {
		if !mb.disabledEventFuncs[id] {
			t.Errorf("%s is not switched off", id)
		}
	}
	if mb.disabledEventFuncs[actions.OpenListingDialog] {
		t.Errorf("%s is switched off though it was not named", actions.OpenListingDialog)
	}

	defer func() {
		if recover() == nil {
			t.Error("an id that is not a default event func's must panic")
		}
	}()
	mb.DisableDefaultEventFuncs("presets_Updat")
}

func TestDisableDefaultEventFuncsExcept(t *testing.T) {
	mb := New().Model(&disableDefaultEventsModel{})
	mb.DisableDefaultEventFuncsExcept(actions.OpenListingDialog)
	for _, d := range mb.defaultEventFuncs() {
		if got, want := mb.disabledEventFuncs[d.id], d.id != actions.OpenListingDialog; got != want {
			t.Errorf("%s switched off = %v, want %v", d.id, got, want)
		}
	}

	defer func() {
		if recover() == nil {
			t.Error("keeping an id that is not a default event func's must panic")
		}
	}()
	New().Model(&disableDefaultEventsModel{}).DisableDefaultEventFuncsExcept("presets_OpenListingDialg")
}

func TestDisableDefaultEventFuncsExceptIgnoresDuplicates(t *testing.T) {
	mb := New().Model(&disableDefaultEventsModel{})
	mb.DisableDefaultEventFuncsExcept(actions.OpenListingDialog, actions.OpenListingDialog)
	if mb.disabledEventFuncs[actions.OpenListingDialog] || !mb.disabledEventFuncs[actions.New] {
		t.Fatal("duplicate IDs should have the same effect as a single ID")
	}
}
