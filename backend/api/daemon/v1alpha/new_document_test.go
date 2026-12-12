package daemon

import (
	"testing"
	"time"

	"seed/backend/blob"
	"seed/backend/core/coretest"
	daemon "seed/backend/genproto/daemon/v1alpha"

	"github.com/ipfs/go-cid"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func TestStoreNewDocument(t *testing.T) {
	srv := newTestServer(t, "alice")
	alice := coretest.NewTester("alice").Account
	ctx := t.Context()
	at := time.Now().Round(blob.ClockPrecision)

	attempt := func(title string) *daemon.StoreBlobsRequest {
		op, err := blob.NewOpSetKey("name", title)
		require.NoError(t, err)
		change, err := blob.NewChange(alice, cid.Undef, nil, 0, blob.ChangeBody{Ops: []blob.OpMap{op}}, at)
		require.NoError(t, err)
		ref, err := blob.NewRef(alice, at.UnixMilli(), change.CID, alice.Principal(), "/claimed", []cid.Cid{change.CID}, at, blob.VisibilityPublic)
		require.NoError(t, err)
		return &daemon.StoreBlobsRequest{Blobs: []*daemon.Blob{
			{Cid: change.CID.String(), Data: change.Data},
			{Cid: ref.CID.String(), Data: ref.Data},
		}}
	}
	wrongArea := attempt("Wrong area")
	wrongArea.Area = "private"
	_, areaErr := srv.StoreNewDocument(ctx, wrongArea)
	require.Equal(t, codes.InvalidArgument, status.Code(areaErr), "%v", areaErr)

	first := attempt("First")
	got, err := srv.StoreNewDocument(ctx, first)
	require.NoError(t, err)
	require.Equal(t, []string{first.Blobs[0].Cid, first.Blobs[1].Cid}, got.Cids)
	second := attempt("Second")
	_, err = srv.StoreNewDocument(ctx, second)
	require.Equal(t, codes.AlreadyExists, status.Code(err), "%v", err)
	replay, err := srv.StoreNewDocument(ctx, first)
	require.NoError(t, err)
	require.Equal(t, got.Cids, replay.Cids)

	_, err = srv.StoreNewDocument(ctx, &daemon.StoreBlobsRequest{Blobs: []*daemon.Blob{first.Blobs[0], second.Blobs[1]}})
	require.Equal(t, codes.InvalidArgument, status.Code(err), "%v", err)
}

func TestStoreDocumentOverwrite(t *testing.T) {
	srv := newTestServer(t, "alice")
	alice := coretest.NewTester("alice").Account
	ctx := t.Context()
	at := time.Now().Round(blob.ClockPrecision)

	genesis, err := blob.NewChange(alice, cid.Undef, nil, 0, blob.ChangeBody{}, at)
	require.NoError(t, err)

	pair := func(title string) []*daemon.Blob {
		t.Helper()

		change, ts := genesis, at

		if title != "" {
			var err error

			op, err := blob.NewOpSetKey("name", title)
			require.NoError(t, err)
			ts = at.Add(time.Second)
			change, err = blob.NewChange(alice, genesis.CID, []cid.Cid{genesis.CID}, 1, blob.ChangeBody{Ops: []blob.OpMap{op}}, ts)
			require.NoError(t, err)
		}

		ref, err := blob.NewRef(alice, at.UnixMilli(), genesis.CID, alice.Principal(), "/claimed", []cid.Cid{change.CID}, ts, blob.VisibilityPublic)
		require.NoError(t, err)

		return []*daemon.Blob{{Cid: change.CID.String(), Data: change.Data}, {Cid: ref.CID.String(), Data: ref.Data}}
	}

	_, err = srv.StoreNewDocument(ctx, &daemon.StoreBlobsRequest{Blobs: pair("")})
	require.NoError(t, err)

	overwrite := &daemon.StoreDocumentOverwriteRequest{Blobs: pair("Replacement")}
	_, err = srv.StoreDocumentOverwrite(ctx, overwrite)
	require.Equal(t, codes.InvalidArgument, status.Code(err), "%v", err)
	overwrite.ExpectedVersion = genesis.CID.String()

	got, err := srv.StoreDocumentOverwrite(ctx, overwrite)
	require.NoError(t, err)
	require.Equal(t, []string{overwrite.Blobs[0].Cid, overwrite.Blobs[1].Cid}, got.Cids)
	replay, err := srv.StoreDocumentOverwrite(ctx, overwrite)
	require.NoError(t, err)
	require.Equal(t, got.Cids, replay.Cids)

	_, err = srv.StoreDocumentOverwrite(ctx, &daemon.StoreDocumentOverwriteRequest{ExpectedVersion: overwrite.ExpectedVersion, Blobs: pair("Stale")})
	require.Equal(t, codes.Aborted, status.Code(err), "%v", err)
}
