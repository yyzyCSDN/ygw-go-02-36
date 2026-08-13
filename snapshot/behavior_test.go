package snapshot

import (
	"testing"
)

func TestRemoveMissing(t *testing.T) { Remove(map[string]int{}, "x") }
