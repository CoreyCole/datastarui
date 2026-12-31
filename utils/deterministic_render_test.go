package utils

import "testing"

func TestDataClassRenderingIsDeterministic(t *testing.T) {
	keys := []string{"zeta", "alpha", "middle", "beta", "omega", "delta", "gamma", "epsilon", "eta", "theta"}
	classes := make(map[string]string)
	builder := NewDataClass()
	for _, key := range keys {
		classes[key] = "$" + key
		builder.Add(key, "false")
		builder.Add(key, "$"+key)
	}
	want := "{'alpha': $alpha, 'beta': $beta, 'delta': $delta, 'epsilon': $epsilon, 'eta': $eta, 'gamma': $gamma, 'middle': $middle, 'omega': $omega, 'theta': $theta, 'zeta': $zeta}"
	renders := map[string]func() string{
		"builder": builder.Build,
		"signals": func() string { return Signals("test", nil).DataClass(classes) },
	}
	for name, render := range renders {
		t.Run(name, func(t *testing.T) {
			first := render()
			if first != want {
				t.Fatalf("got %s, want %s", first, want)
			}
			for i := 0; i < 100; i++ {
				if got := render(); got != first {
					t.Fatalf("render %d differs:\n%s\n%s", i, first, got)
				}
			}
		})
	}

	quoted := map[string]string{"z'class": "$z", "a": "$a"}
	const wantQuoted = `{'a': $a, 'z\'class': $z}`
	if got := Signals("test", nil).DataClass(quoted); got != wantQuoted {
		t.Errorf("escaped class: got %s, want %s", got, wantQuoted)
	}
	if got := NewDataClass().Build(); got != "{}" {
		t.Errorf("empty builder = %s", got)
	}
	if got := Signals("test", nil).DataClass(nil); got != "{}" {
		t.Errorf("empty signals data-class = %s", got)
	}
}

func TestSignalsRenderingIsDeterministic(t *testing.T) {
	signals := map[string]any{
		"zeta":  true,
		"alpha": map[string]any{"z": 1, "a": 2, "m": 3},
		"beta":  "b",
		"delta": "d",
	}
	const want = `{"test_id":{"alpha":{"a":2,"m":3,"z":1},"beta":"b","delta":"d","zeta":true}}`
	for i := 0; i < 100; i++ {
		if got := Signals("test-id", signals).DataSignals; got != want {
			t.Fatalf("render %d: got %s, want %s", i, got, want)
		}
	}
}
