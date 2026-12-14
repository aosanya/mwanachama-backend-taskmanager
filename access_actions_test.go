package mwanachamataskmanager

import (
	"encoding/json"
	"regexp"
	"testing"
)

func declaredActions(t *testing.T) map[string]bool {
	t.Helper()
	found := map[string]bool{}
	for _, m := range regexp.MustCompile(`"action":\s*"([^"]+)"`).FindAllSubmatch(Operations(), -1) {
		found[string(m[1])] = true
	}
	if !json.Valid(Operations()) || len(found) == 0 {
		t.Fatal("operations are not read")
	}
	return found
}

func TestEveryBacklogActionIsDeclared(t *testing.T) {
	declared := declaredActions(t)
	for action := range BacklogAccessActions {
		if !declared[action] {
			t.Errorf("%s is listed for backlog access but declared by no operation", action)
		}
	}
}

func TestMovingActionsAreWriteActions(t *testing.T) {
	for action := range TaskMoveActions {
		if !BacklogAccessActions[action] {
			t.Errorf("%s moves a task but is not an access action", action)
		}
	}
}

func TestActionSetMergesLists(t *testing.T) {
	got := ActionSet([]string{"a", "b"}, []string{"b", "c"})
	if len(got) != 3 || !got["a"] || !got["c"] {
		t.Fatalf("got %v", got)
	}
}
