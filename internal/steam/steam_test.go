package steam

import (
	"strings"
	"testing"
)

const sample = "\"AppState\"\n{\n\t\"appid\"\t\t\"620\"\n\t\"LauncherPath\"\t\t\"C:\\\\Program Files (x86)\\\\Steam\\\\steam.exe\"\n\t\"name\"\t\t\"A \\\"quoted\\\" game\"\n\t\"StateFlags\"\t\t\"70\"\n\t\"installdir\"\t\t\"Game\"\n\t\"InstalledDepots\"\n\t{\n\t\t\"621\"\n\t\t{\n\t\t\t\"manifest\"\t\t\"123\"\n\t\t\t\"size\"\t\t\"5\"\n\t\t}\n\t}\n}\n"

func TestVDFRoundTrip(t *testing.T) {
	n, err := ParseVDF(sample)
	if err != nil {
		t.Fatal(err)
	}
	if got := n.Format(); got != sample {
		t.Fatalf("round trip differs:\n%s", got)
	}
	if s := n.Get("appstate").Str("LauncherPath"); s != `C:\Program Files (x86)\Steam\steam.exe` {
		t.Fatal(s)
	}
}

func TestVDFRejectsGarbage(t *testing.T) {
	for _, s := range []string{`"a"`, `"a" {`, `}`, `{`, `"a" "b`, strings.Repeat(`"a" {`, 500)} {
		if _, err := ParseVDF(s); err == nil {
			t.Errorf("accepted %q", s[:min(len(s), 20)])
		}
	}
}

func TestLocalizeManifest(t *testing.T) {
	out, err := LocalizeManifest(sample, `D:\Steam\steam.exe`)
	if err != nil {
		t.Fatal(err)
	}
	n, _ := ParseVDF(out)
	st := n.Get("AppState")
	if st.Str("LauncherPath") != `D:\Steam\steam.exe` || st.Str("StateFlags") != "6" {
		t.Fatal(out)
	}
}

func TestDirNames(t *testing.T) {
	for _, s := range []string{"", ".", "..", "a/b", `a\b`, "C:", "nul", "COM1.txt", "a.", "a ", "a:b", "x\x00"} {
		if ValidDirName(s) {
			t.Errorf("accepted %q", s)
		}
	}
	for _, s := range []string{"Portal 2", "Wiedźmin 3", "common.v2", ".hidden", "Command"} {
		if !ValidDirName(s) {
			t.Errorf("rejected %q", s)
		}
	}
}
