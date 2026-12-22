package main

import (
	"slices"
	"testing"
)

func TestParseScreens(t *testing.T) {
	out := "There are screens on:\n\t12.luncher-menu\t(12/22/26 10:00:00)\t(Detached)\n\t34.luncher-fs25\t(12/22/26 10:01:00)\t(Attached)\n\t56.autre\t(Detached)\n3 Sockets in /run/screen/S-root.\n"
	if l := parseScreens(out); !slices.Equal(l, []string{"34.luncher-fs25", "12.luncher-menu"}) {
		t.Fatal(l)
	}
}
