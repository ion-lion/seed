package documents

import (
	"encoding/json"
	"os"
	"path/filepath"
	"seed/backend/blob"
	"seed/backend/core/coretest"
	documents "seed/backend/genproto/documents/v3alpha"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/proto"
)

func TestRead14GatewayProbeCapture(t *testing.T) {
	dir := os.Getenv("READ14_GATEWAY_CAPTURE")
	require.NotEmpty(t, dir)
	require.NoError(t, os.MkdirAll(dir, 0700))
	ctx := t.Context()
	srv := newTestDocsAPI(t, "alice") // in-memory SQLite/index and key store, no p2p node
	account := srv.me.Account.Principal()
	subject := coretest.NewTester("bob").Account.Principal()
	created := time.Unix(1700000000, 123000000).UTC()
	updated := created.Add(2 * time.Second)
	const oldName, newName = "Read14 historical contact", "Read14 current contact"
	old := mustCreateContactWithSubscribe(ctx, t, srv.idx, &srv.me, "", subject, oldName, &blob.ContactSubscribe{Site: true}, created)
	current := mustCreateContactWithSubscribe(ctx, t, srv.idx, &srv.me, old.TSID(), subject, newName, &blob.ContactSubscribe{Profile: true}, updated)
	require.NotEqual(t, old.CID, current.CID)
	record := (blob.RecordID{Authority: account, TSID: old.TSID()}).String()
	iri := "hm://" + record
	oldCID, currentCID := old.CID.String(), current.CID.String()
	// Expectations are fixture inputs and blob CIDs, not values read from GetResource.
	manifest, err := json.MarshalIndent(map[string]any{
		"record": record, "account": account.String(), "subject": subject.String(),
		"oldCID": oldCID, "currentCID": currentCID, "oldName": oldName, "newName": newName,
		"created": map[string]any{"seconds": created.Unix(), "nanos": created.Nanosecond()},
		"updated": map[string]any{"seconds": updated.Unix(), "nanos": updated.Nanosecond()},
	}, "", "  ")
	require.NoError(t, err)
	require.NoError(t, os.WriteFile(filepath.Join(dir, "fixture.json"), manifest, 0600))
	for _, tc := range []struct{ file, iri string }{
		{"old", iri + "?v=" + oldCID},
		{"new", iri + "?v=" + currentCID},
		{"latest", iri},
		{"override", iri + "?v=" + oldCID + "&l"},
	} {
		resp, err := srv.GetResource(ctx, &documents.GetResourceRequest{Iri: tc.iri})
		require.NoError(t, err, tc.iri)
		require.NotNil(t, resp.GetContact(), tc.iri)
		wire, err := (proto.MarshalOptions{Deterministic: true}).Marshal(resp)
		require.NoError(t, err)
		require.NoError(t, os.WriteFile(filepath.Join(dir, tc.file+".pb"), wire, 0600))
		t.Logf("capture=%s iri=%s wire=%d version=%q name=%q record=%s subject=%s", tc.file, tc.iri, len(wire), resp.Version, resp.GetContact().Name, resp.GetContact().Id, resp.GetContact().Subject)
	}
}
