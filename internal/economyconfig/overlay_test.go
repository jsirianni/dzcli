package economyconfig

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestHostStockOverlay(t *testing.T) {
	dir := t.TempDir()
	put := func(name, data string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(dir, name), []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
	}
	const xmlCore = `<economycore><!-- dzcli:host-stock --><ce folder=".">
 <file type="types" name="types_dsg.xml"/>
 <file type="events" name="events_dsg.xml"/>
 <file type="spawnabletypes" name="attachments.xml"/>
 </ce></economycore>`
	const core = "cfgeconomycore.xml"
	put(core, strings.Replace(xmlCore, "dzcli:host-stock", "stock", 1))
	if _, err := InspectEconomy(dir); err == nil {
		t.Fatal("unmarked core accepted missing stock")
	}
	put(core, xmlCore)
	statuses, err := InspectEconomy(dir)
	if err != nil || len(statuses) != 4 {
		t.Fatalf("missing refs: %v %v", statuses, err)
	}
	for _, status := range statuses[1:] {
		if status.Err == nil {
			t.Fatalf("expected missing custom file: %+v", status)
		}
	}
	put("types_dsg.xml", `<types><type name="TOC_SAS"><nominal>1</nominal><min>2</min><category name="vehicles"/></type></types>`)
	put("events_dsg.xml", "<events/>")
	put("attachments.xml", "<spawnabletypes/>")
	statuses, err = InspectEconomy(dir)
	if err != nil || len(statuses) != 4 || len(statuses[0].Warnings) != 2 {
		t.Fatalf("overlay: %+v %v", statuses, err)
	}
	for _, status := range statuses {
		if status.Err != nil {
			t.Fatal(status.Err)
		}
	}
	if st := statuses[1]; st.Kind != "types" || st.TypeCount != 1 || len(st.Warnings) != 1 || !strings.Contains(st.Warnings[0], "min greater") {
		t.Fatalf("type status: %+v", st)
	}
	put("types_dsg.xml", "<invalid/>")
	put("attachments.xml", "<invalid/>")
	put("events_dsg.xml", "<invalid/>")
	statuses, err = InspectEconomy(dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, status := range statuses[1:] {
		if status.Err == nil {
			t.Fatalf("accepted invalid %s", status.Path)
		}
	}
	put("cfglimitsdefinition.xml", "<invalid/>")
	if _, err := InspectEconomy(dir); err == nil {
		t.Fatal("accepted broken limits")
	}
}

func TestExplicitStockPlaceholder(t *testing.T) {
	for _, tc := range []struct {
		name, content string
		valid         bool
	}{
		{"AnimalDog", "<!-- dzcli:stock-placeholder -->", true},
		{"AnimalDog", "", false},
		{"VehicleTOCSAS", "<!-- dzcli:stock-placeholder -->", false},
		{"AnimalDog", "<!-- dzcli:stock-placeholder --><pos x=\"bad\"/>", false},
		{"AnimalDog", "<!-- dzcli:stock-placeholder --><typo/>", false},
	} {
		data := `<eventposdef><event name="` + tc.name + `">` + tc.content + `</event></eventposdef>`
		_, err := ParseEventSpawnsData([]byte(data), "spawns.xml")
		if (err == nil) != tc.valid {
			t.Errorf("%s: %v", data, err)
		}
	}
}
