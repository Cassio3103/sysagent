package coletor

import "testing"

func TestArredondar(t *testing.T) {
	casos := []struct {
		entrada  float64
		esperado float64
	}{
		{3.878583474741086, 3.88},
		{50.4, 50.4},
		{0, 0},
		{19.904, 19.9},
		{19.906, 19.91},
	}

	for _, c := range casos {
		if obtido := arredondar(c.entrada); obtido != c.esperado {
			t.Errorf("arredondar(%v): obtido %v, esperado %v", c.entrada, obtido, c.esperado)
		}
	}
}
