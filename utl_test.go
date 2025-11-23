package utl

import "testing"

func TestKeyValuePair(t *testing.T) {
	data1 := Pair[string, int]("cost", 100)
	if data1.Key != "cost" {
		t.Errorf("got '%v', want 'cost'", data1.Key)
	}
	if data1.Value != 100 {
		t.Errorf("got '%v', want 100", data1.Value)
	}

	data2 := Pair[int, float32](10, 99.9)

	if data2.Key != 10 {
		t.Errorf("got '%v', want 10", data1.Key)
	}

	if data2.Value != 99.9 {
		t.Errorf("got '%v', want 99.9", data2.Value)
	}
}
