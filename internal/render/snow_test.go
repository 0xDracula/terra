package render

import "testing"

func TestSnowlineDescendsWhenCold(t *testing.T) {
	cold := snowlineFor(0)
	warm := snowlineFor(1)

	if cold != snowLo {
		t.Fatalf("cold snowline = %.3f, want %.3f", cold, snowLo)
	}
	if warm != snowHi {
		t.Fatalf("warm snowline = %.3f, want %.3f", warm, snowHi)
	}
	if cold >= warm {
		t.Fatalf("cold snowline %.3f should sit below warm %.3f", cold, warm)
	}

	mid := snowlineFor(0.5)
	if mid <= cold || mid >= warm {
		t.Fatalf("mid snowline %.3f should fall between %.3f and %.3f", mid, cold, warm)
	}
}
