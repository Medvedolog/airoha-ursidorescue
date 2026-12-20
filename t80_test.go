package main

import "testing"

func TestT80PinnedPairs(t *testing.T) {
	a := &App{root: "."}
	for _, p := range profiles {
		if p.PreloaderSHA == p.UBISHA || p.RepairSHA == p.RAMFIPSHA {
			t.Fatal(p.ID, "mixed roles")
		}
		image, _, _, err := a.rescueProfileBL2(p)
		if err != nil || shaHex(image) != p.BL2SHA {
			t.Fatal(p.ID, err)
		}
		f, _, err := a.rescueProfileFIP(p)
		if err != nil || shaHex(f) != p.RepairSHA {
			t.Fatal(p.ID, err)
		}
		p.UBIRel = p.PreloaderRel
		if _, _, _, err = a.rescueProfileBL2(p); err == nil {
			t.Fatal("UART preloader accepted as UBI")
		}
	}
}
