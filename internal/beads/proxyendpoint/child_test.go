package proxyendpoint

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

// validChildRecord is the record bd publishes for the Dolt child its proxy
// fronts: the child's own PID and port, kind dolt-backend, the same root id and
// a birth token.
func validChildRecord(t *testing.T, root string, pid, port int) Record {
	t.Helper()
	id, err := RootID(root)
	if err != nil {
		t.Fatalf("RootID(%s): %v", root, err)
	}
	return Record{
		PID:    pid,
		Port:   port,
		Schema: SchemaV2,
		Kind:   ChildRecordKind,
		Birth:  BirthToken("boot-2", "11223344"),
		RootID: id,
	}
}

func writeChildRecord(t *testing.T, root string, rec Record) {
	t.Helper()
	data, err := json.Marshal(rec)
	if err != nil {
		t.Fatalf("marshal child record: %v", err)
	}
	if err := os.WriteFile(ChildPIDPath(root), data, 0o644); err != nil {
		t.Fatalf("write %s: %v", ChildPIDPath(root), err)
	}
}

// childDoltArgv is the argv bd's proxy hands its Dolt child: dolt's own binary,
// the server verb, and the config bd rendered in this proxy root.
func childDoltArgv(root string) []string {
	return []string{
		"/home/operator/.local/share/mise/installs/github-dolt/2.7.8-dc.1/bin/dolt",
		"sql-server",
		"--config", filepath.Join(root, "proxy-child.launch-config.yaml"),
	}
}

func TestInspectChildVerdictTable(t *testing.T) {
	root := t.TempDir()
	rec := validChildRecord(t, root, 5150, 46001)
	writeChildRecord(t, root, rec)

	otherRoot := t.TempDir()

	cases := []struct {
		name         string
		table        fakeTable
		wantVerdict  Verdict
		wantEvidence Evidence
		wantBirth    BirthOutcome
	}{
		{
			name: "live child with argv and birth",
			table: fakeTable{
				alive: map[int]bool{rec.PID: true},
				argv:  map[int][]string{rec.PID: childDoltArgv(root)},
				birth: map[int]string{rec.PID: rec.Birth},
			},
			wantVerdict:  VerdictLive,
			wantEvidence: EvidenceArgvBirth,
			wantBirth:    BirthMatch,
		},
		{
			name: "dead pid",
			table: fakeTable{
				alive: map[int]bool{rec.PID: false},
			},
			wantVerdict: VerdictDead,
		},
		{
			// The hijack the record cannot rule out on its own: a recycled PID
			// that is not bd's Dolt child for this root.
			name: "recycled pid running something else",
			table: fakeTable{
				alive: map[int]bool{rec.PID: true},
				argv:  map[int][]string{rec.PID: {"/usr/bin/vim", "notes.md"}},
			},
			wantVerdict: VerdictForeignProcess,
		},
		{
			name: "dolt server for another root",
			table: fakeTable{
				alive: map[int]bool{rec.PID: true},
				argv:  map[int][]string{rec.PID: childDoltArgv(otherRoot)},
			},
			wantVerdict: VerdictForeignProcess,
		},
		{
			name: "same argv, another birth",
			table: fakeTable{
				alive: map[int]bool{rec.PID: true},
				argv:  map[int][]string{rec.PID: childDoltArgv(root)},
				birth: map[int]string{rec.PID: BirthToken("boot-3", "1")},
			},
			wantVerdict:  VerdictBirthMismatch,
			wantEvidence: EvidenceArgv,
			wantBirth:    BirthMismatch,
		},
		{
			name: "birth unavailable stays live on argv",
			table: fakeTable{
				alive:    map[int]bool{rec.PID: true},
				argv:     map[int][]string{rec.PID: childDoltArgv(root)},
				birthErr: map[int]error{rec.PID: ErrBirthUnavailable},
			},
			wantVerdict:  VerdictLive,
			wantEvidence: EvidenceArgv,
			wantBirth:    BirthUnavailable,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ep := InspectChild(root, tc.table.table())
			if ep.Verdict != tc.wantVerdict {
				t.Fatalf("verdict = %v, want %v (err %v)", ep.Verdict, tc.wantVerdict, ep.Err)
			}
			if tc.wantEvidence != 0 && ep.Liveness.Evidence != tc.wantEvidence {
				t.Fatalf("evidence = %v, want %v", ep.Liveness.Evidence, tc.wantEvidence)
			}
			if tc.wantBirth != 0 && ep.Liveness.Birth != tc.wantBirth {
				t.Fatalf("birth = %v, want %v", ep.Liveness.Birth, tc.wantBirth)
			}
		})
	}
}

func TestInspectChildRejectsTheProxysOwnRecordAndANonChildKind(t *testing.T) {
	root := t.TempDir()
	proxyRec := validRecord(t, root)
	writeChildRecord(t, root, proxyRec)

	if ep := InspectChild(root, fakeTable{}.table()); ep.Verdict != VerdictNotOurs {
		t.Fatalf("proxy record at the child path answered %v, want VerdictNotOurs", ep.Verdict)
	}
}

func TestInspectChildNoRecordAndMalformed(t *testing.T) {
	root := t.TempDir()
	if ep := InspectChild(root, fakeTable{}.table()); ep.Verdict != VerdictNoRecord {
		t.Fatalf("no record answered %v, want VerdictNoRecord", ep.Verdict)
	}
	if err := os.WriteFile(ChildPIDPath(root), []byte("{"), 0o644); err != nil {
		t.Fatalf("write malformed: %v", err)
	}
	if ep := InspectChild(root, fakeTable{}.table()); ep.Verdict != VerdictMalformed {
		t.Fatalf("malformed record answered %v, want VerdictMalformed", ep.Verdict)
	}
}
