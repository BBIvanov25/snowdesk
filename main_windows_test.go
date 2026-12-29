package main

import "testing"

func TestSkipWindow(t *testing.T) {
	for _, tc := range []struct {
		class  string
		ws, ex uintptr
		skip   bool
	}{
		{"tooltips_class32", 0, 0, true},
		{"#32768", 0, 0, true},
		{"Chrome_WidgetWin_1", 0x80000000, 0x08000000, true},
		{"Chrome_WidgetWin_1", 0x80000000, 0, true},
		{"Chrome_WidgetWin_1", 0x80c40000, 0, false},
		{"BorderlessApp", 0x80000000, 0x40000, false},
	} {
		if skipWindow(tc.class, tc.ws, tc.ex) != tc.skip {
			t.Errorf("unexpected window filter result for %+v", tc)
		}
	}
}
