package blob

import (
	"cmp"
	"slices"
	"testing"
	"time"

	"seed/backend/core"
	"seed/backend/core/coretest"
	"seed/backend/storage"
	"seed/backend/util/must"

	blocks "github.com/ipfs/go-block-format"
	"github.com/ipfs/go-cid"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func TestPutDocumentOverwrite(t *testing.T) {
	ctx := t.Context()
	idx, err := OpenIndex(ctx, storage.MakeTestDB(t), zap.NewNop())
	require.NoError(t, err)
	alice := coretest.NewTester("alice").Account
	bob := coretest.NewTester("bob").Account
	at := time.Now().Round(ClockPrecision)
	const path = "/imported"

	iri := must.Do2(NewIRI(alice.Principal(), path))
	area := Area{Space: alice.Principal(), Kind: AreaPublic}
	generation := at.UnixMilli()
	seed := must.Do2(NewChange(alice, cid.Undef, nil, 0, ChangeBody{}, at))
	seedRef := must.Do2(NewRef(alice, generation, seed.CID, alice.Principal(), path, []cid.Cid{seed.CID}, at, VisibilityPublic))
	require.NoError(t, idx.PutNewDocument(ctx, []blocks.Block{seed, seedRef}))

	attemptAt := func(signer *core.KeyPair, path, title string, depth int, deps ...cid.Cid) []blocks.Block {
		slices.SortFunc(deps, func(a, b cid.Cid) int { return cmp.Compare(a.KeyString(), b.KeyString()) })
		stamp := at.Add(time.Duration(depth) * time.Second)
		change := must.Do2(NewChange(signer, seed.CID, deps, depth, ChangeBody{
			Ops: []OpMap{must.Do2(NewOpSetKey("title", title))},
		}, stamp))
		ref := must.Do2(NewRef(signer, generation, seed.CID, alice.Principal(), path, []cid.Cid{change.CID}, stamp, VisibilityPublic))
		return []blocks.Block{change, ref}
	}
	attempt := func(signer *core.KeyPair, title string, depth int, deps ...cid.Cid) []blocks.Block {
		return attemptAt(signer, path, title, depth, deps...)
	}
	assertHead := func(t *testing.T, head cid.Cid) {
		t.Helper()

		state, err := idx.ResolveLatest(ctx, iri)
		require.NoError(t, err)
		require.Equal(t, generation, state.Generation)
		require.Equal(t, []cid.Cid{head}, state.Heads)
	}
	assertAbsent := func(t *testing.T, pair []blocks.Block) {
		t.Helper()

		for _, b := range pair {
			has, err := idx.Has(ctx, b.Cid())
			require.NoError(t, err)
			require.False(t, has, "rolled-back blob %s", b.Cid())
		}
	}
	original := NewVersion(seed.CID)

	t.Run("unauthorized Ref leaves no blobs", func(t *testing.T) {
		denied := attempt(bob, "Denied", 1, seed.CID)
		err := idx.PutDocumentOverwrite(ctx, original, denied)
		require.Equal(t, codes.FailedPrecondition, status.Code(err), "%v", err)
		assertAbsent(t, denied)
		assertHead(t, seed.CID)
	})

	t.Run("rollback if incoming Change wakes a faster successor", func(t *testing.T) {
		claim := attempt(alice, "Incoming", 1, seed.CID)
		future := attempt(alice, "Future", 2, claim[0].Cid())
		require.NoError(t, idx.Place(ctx, Send{Area: area, Origin: OriginFetched}, future))
		assertHead(t, seed.CID)

		err := idx.PutDocumentOverwrite(ctx, original, claim)
		require.Equal(t, codes.Aborted, status.Code(err), "%v", err)
		assertAbsent(t, claim)
		assertHead(t, seed.CID)
	})

	t.Run("one concurrent winner and exact replay after a later edit", func(t *testing.T) {
		pairs := [][]blocks.Block{
			attempt(alice, "First", 1, seed.CID),
			attempt(alice, "Second", 1, seed.CID),
		}
		start := make(chan struct{})
		type result struct {
			i   int
			err error
		}

		done := make(chan result, len(pairs))
		for i, pair := range pairs {
			go func() {
				<-start
				done <- result{i, idx.PutDocumentOverwrite(ctx, original, pair)}
			}()
		}

		close(start)

		winner, loser := <-done, <-done
		if winner.err != nil {
			winner, loser = loser, winner
		}

		require.NoError(t, winner.err)
		require.Equal(t, codes.Aborted, status.Code(loser.err), "%v", loser.err)
		assertAbsent(t, pairs[loser.i])

		success := pairs[winner.i]
		head := success[0].Cid()
		assertHead(t, head)
		require.NoError(t, idx.PutDocumentOverwrite(ctx, original, success))
		later := attempt(alice, "Later", 2, head)
		require.NoError(t, idx.PutDocumentOverwrite(ctx, NewVersion(head), later))
		require.NoError(t, idx.PutDocumentOverwrite(ctx, original, success))
		assertHead(t, later[0].Cid())
		historical, err := idx.ResolveVersion(ctx, iri, []cid.Cid{seed.CID})
		require.NoError(t, err)
		require.Equal(t, []cid.Cid{seed.CID}, historical.Heads)

		stale := attempt(alice, "Stale", 1, seed.CID)
		err = idx.PutDocumentOverwrite(ctx, original, stale)
		require.Equal(t, codes.Aborted, status.Code(err), "%v", err)
		assertAbsent(t, stale)
		err = idx.PutDocumentOverwrite(ctx, NewVersion(head), success)
		require.Equal(t, codes.InvalidArgument, status.Code(err), "%v", err)
	})
	t.Run("joins all preview heads without discarding history", func(t *testing.T) {
		const joinPath = "/join"

		joinIRI := must.Do2(NewIRI(alice.Principal(), joinPath))
		ref := must.Do2(NewRef(alice, generation, seed.CID, alice.Principal(), joinPath, []cid.Cid{seed.CID}, at, VisibilityPublic))
		require.NoError(t, idx.PutNewDocument(ctx, []blocks.Block{seed, ref}))

		branches := [][]blocks.Block{
			attemptAt(alice, joinPath, "Branch one", 1, seed.CID),
			attemptAt(alice, joinPath, "Branch two", 1, seed.CID),
		}
		for _, branch := range branches {
			require.NoError(t, idx.PlaceLocal(ctx, branch...))
		}

		left, right := branches[0][0].Cid(), branches[1][0].Cid()
		partial := attemptAt(alice, joinPath, "Partial preview", 2, left)
		err := idx.PutDocumentOverwrite(ctx, NewVersion(left), partial)
		require.Equal(t, codes.Aborted, status.Code(err), "%v", err)
		assertAbsent(t, partial)

		all := attemptAt(alice, joinPath, "Combined", 2, left, right)
		require.NoError(t, idx.PutDocumentOverwrite(ctx, NewVersion(left, right), all))
		latest, err := idx.ResolveLatest(ctx, joinIRI)
		require.NoError(t, err)
		require.Equal(t, []cid.Cid{all[0].Cid()}, latest.Heads)
		old, err := idx.ResolveVersion(ctx, joinIRI, []cid.Cid{left, right})
		require.NoError(t, err)
		require.ElementsMatch(t, []cid.Cid{left, right}, old.Heads)
	})
}
