package health

import "testing"

func TestCheck(t *testing.T) {
	st := Check("KubePulse-Monitor")
	if !st.Healthy {
		t.Fatal("expected healthy status")
	}
}
