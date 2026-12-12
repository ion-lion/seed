package blob

import (
	"context"

	"seed/backend/util/sqlite"

	blocks "github.com/ipfs/go-block-format"
	"github.com/ipfs/go-cid"
	cbornode "github.com/ipfs/go-ipld-cbor"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// PutDocumentOverwrite publishes one signed Change and Ref on top of all heads
// of the expected version. The caller expresses the replacement as Change ops;
// this preserves the document's address, generation and prior versions.
func (idx *Index) PutDocumentOverwrite(ctx context.Context, expected Version, blks []blocks.Block) error {
	if len(blks) != 2 || blockType(blks[0]) != TypeChange || blockType(blks[1]) != TypeRef {
		return status.Error(codes.InvalidArgument, "expected one Change followed by one Ref")
	}

	var change Change

	if err := cbornode.DecodeInto(blks[0].RawData(), &change); err != nil ||
		!change.Genesis.Defined() || change.Depth <= 0 || len(change.Deps) == 0 {
		return status.Error(codes.InvalidArgument, "expected a non-genesis Change with history")
	}

	// The signed dependencies bind the version even on the exact-replay path.
	if expected != NewVersion(change.Deps...) {
		return status.Error(codes.InvalidArgument, "expected version must match the signed Change dependencies")
	}

	r, err := decodeRef(blks[1].Cid(), blks[1].RawData())
	if err != nil {
		return status.Error(codes.InvalidArgument, "invalid signed document Ref")
	}

	v := r.Decoded
	if v.Path == "" || v.Redirect != nil || len(v.Heads) != 1 ||
		!v.Heads[0].Equals(blks[0].Cid()) || !v.GenesisBlob.Equals(change.Genesis) || !v.Signer.Equal(change.Signer) ||
		(v.Visibility != VisibilityPublic && v.Visibility != VisibilityDefault) {
		return status.Error(codes.InvalidArgument, "expected a live child Ref pointing to the submitted Change by the same signer")
	}

	iri, err := NewIRI(v.Space(), v.Path)
	if err != nil {
		return status.Error(codes.InvalidArgument, "invalid document address")
	}

	area, err := areaForVisibility(v.Space(), v.Visibility)
	if err != nil {
		return err
	}

	claim := &overwriteDocumentClaim{idx: idx, ref: newDocumentClaim{iri, r.CID}, target: v, expected: expected}

	return idx.place(ctx, Send{Area: area, Origin: OriginLocal}, blks, claim)
}

type overwriteDocumentClaim struct {
	idx      *Index
	ref      newDocumentClaim
	target   *Ref
	expected Version
}

func (c *overwriteDocumentClaim) beforeWrite(conn *sqlite.Conn) (bool, error) {
	_, exact, err := c.ref.state(conn)
	if err != nil || exact {
		return exact, err
	}

	return false, c.requireLatest(conn, c.expected)
}

func (c *overwriteDocumentClaim) afterWrite(conn *sqlite.Conn) error {
	_, exact, err := c.ref.state(conn)
	if err != nil {
		return err
	}

	if !exact {
		return status.Error(codes.FailedPrecondition, "signed document Ref was not indexed")
	}

	// An incoming Change can wake previously stashed Refs. If one of those
	// changes the live state, roll back both writes rather than report success.
	return c.requireLatest(conn, NewVersion(c.target.Heads...))
}

func (c *overwriteDocumentClaim) requireLatest(conn *sqlite.Conn, version Version) error {
	dg, found, err := c.idx.resolveLatestGeneration(conn, c.ref.iri)
	if err != nil && status.Code(err) != codes.FailedPrecondition {
		return err
	}

	conflict := status.Error(codes.Aborted, "document version changed; refresh the import preview")
	if err != nil || !found || dg.Generation != c.target.Generation || dg.Genesis != c.target.GenesisBlob.String() || len(dg.Heads) == 0 {
		return conflict
	}

	vis, closed, err := documentAccess(conn, dg.ResourceID)
	if err != nil {
		return err
	}

	if closed || vis != c.target.Visibility {
		return conflict
	}

	lookup := NewLookupCache(conn)
	heads := make([]cid.Cid, 0, len(dg.Heads))
	for id := range dg.Heads {
		head, err := lookup.CID(id)
		if err != nil {
			return err
		}

		heads = append(heads, head)
	}

	if NewVersion(heads...) != version {
		return conflict
	}

	return nil
}
