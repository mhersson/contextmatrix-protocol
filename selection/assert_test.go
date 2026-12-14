package selection

import "testing"

func truthy(t *testing.T, got bool, msg ...string) {
	t.Helper()

	if !got {
		t.Errorf("%swant true", prefix(msg))
	}
}

func prefix(msg []string) string {
	if len(msg) == 0 {
		return ""
	}

	return msg[0] + ": "
}
