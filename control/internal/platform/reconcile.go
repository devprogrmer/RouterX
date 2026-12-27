package platform

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/sha256"
	"database/sql"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"math"
	"time"

	"github.com/devprogrmer/RouterX/control/internal/fabric"
	"github.com/devprogrmer/RouterX/control/internal/join"
)

var busyHead = errors.New("fabric writer busy")

// ReconcileFabric runs only on the protected deployment authority. The caller
// cannot select a generation. Every proposal names the last signed blob it saw.
func (s *Store) ReconcileFabric(ctx context.Context, dir string, seed []byte) ([]byte, error) {
	if !join.Private(dir) || len(seed) != ed25519.SeedSize || bytes.Equal(seed, make([]byte, ed25519.SeedSize)) {
		return nil, denied
	}
	key := ed25519.NewKeyFromSeed(seed)
	defer clear(key)
	root := key.Public().(ed25519.PublicKey)
	pin, err := approvalFile(dir, "fabric.pub")
	if err != nil || !bytes.Equal(pin, root) {
		return nil, denied
	}
	raw, err := approvalFile(dir, "proposal.json")
	var proposal inventory
	if err != nil || json.Unmarshal(raw, &proposal) != nil || proposal.Generation != 0 || proposal.Members != nil {
		return nil, denied
	}
	canonical, err := json.Marshal(proposal)
	if err != nil || !bytes.Equal(canonical, bytes.TrimSpace(raw)) {
		return nil, denied
	}
	var parent [32]byte
	if proposal.PreviousSHA256 != "" {
		b, err := hex.DecodeString(proposal.PreviousSHA256)
		if err != nil || len(b) != len(parent) || hex.EncodeToString(b) != proposal.PreviousSHA256 {
			return nil, denied
		}
		copy(parent[:], b)
		if parent == [32]byte{} {
			return nil, denied
		}
	}
	// Discovery requires a positive generation. Replace this placeholder
	// under the writer lock before signing, including on an exact retry.
	proposal.Generation = 1
	header, err := json.Marshal(proposal)
	if err != nil {
		return nil, denied
	}
	for attempt := 0; attempt < 3; attempt++ {
		var committed []byte
		var draining bool
		err = s.transaction(ctx, func(tx *sql.Tx) error {
			var locked bool
			lockID := int64(binary.BigEndian.Uint64(root))
			if err := tx.QueryRowContext(ctx, "SELECT pg_try_advisory_xact_lock($1)", lockID).Scan(&locked); err != nil {
				return err
			}
			if !locked {
				return busyHead
			}
			return discoverLive(ctx, tx, dir, header, func(req fabric.PairRequest) error {
				var err error
				committed, err = advanceHead(ctx, tx, key, parent, req, time.Now())
				if err==ErrDraining{
					draining=true
					return nil // persist the admission pause without publishing
				}
				return err
			})
		})
		if err == nil {
			if draining{return nil,ErrDraining}
			return committed, nil
		}
		if err != busyHead || attempt == 2 {
			return nil, err
		}
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After((50 * time.Millisecond) << attempt):
		}
	}
	return nil, busyHead
}

func advanceHead(ctx context.Context, tx *sql.Tx, key ed25519.PrivateKey, parent [32]byte, req fabric.PairRequest, now time.Time) ([]byte, error) {
	root := key.Public().(ed25519.PublicKey)
	raw, err := json.Marshal(req)
	if err != nil {
		return nil, denied
	}
	intent := sha256.Sum256(raw)
	var generation int64
	var prior fabric.Snapshot
	var scheduled,paused bool
	var old, priorParent, priorIntent []byte
	err = tx.QueryRowContext(ctx, `SELECT generation, parent, intent, snapshot, scheduled, paused
		FROM rx_fabric_heads WHERE authority=$1 FOR UPDATE`, []byte(root)).
		Scan(&generation, &priorParent, &priorIntent, &old,&scheduled,&paused)
	switch err {
	case sql.ErrNoRows:
		if parent != [32]byte{} {
			return nil, denied
		}
	case nil:
		if scheduled && !req.Schedule{return nil,denied}
		if len(old) <= ed25519.SignatureSize || json.Unmarshal(old[:len(old)-ed25519.SignatureSize], &prior) != nil ||
			prior.Generation != uint64(generation) || prior.NotBefore > now.Unix() {
			return nil, denied
		}
		if bytes.Equal(priorParent, parent[:]) && bytes.Equal(priorIntent, intent[:]) {
			if paused{return nil,ErrDraining}
			if fabric.ValidatePublication(root, nil, old, now) != nil {
				return nil, denied
			}
			return old, nil
		}
		if sha256.Sum256(old) != parent || generation == math.MaxInt64 {
			return nil, denied
		}
		// Expired preferences cannot authorize assignments. ValidatePublication
		// still authenticates the expired predecessor before advancing.
		if prior.Expires <= now.Unix() {
			req.PreviousSHA256 = ""
		}
	default:
		return nil, err
	}
	req.Generation = uint64(generation + 1)
	preference := old
	if req.PreviousSHA256 == "" {
		preference = nil
	}
	var next []byte
	if req.Schedule {
		var samples map[string]sample
		if preference!=nil{
			samples,err=currentSamples(ctx,tx,old,now)
            if err==nil {err=applyFence(ctx,tx,root,prior,samples)}
			if err!=nil{return nil,err}
		}
		req.Members=append([]fabric.Member(nil),req.Members...)
		load:=scheduleMembers(&req,prior,samples)
		next,err=fabric.ScheduledPairs(req,key,preference,now,load)
	}else{
		next,err=fabric.NextPairs(req,key,preference,now)
	}
	if err != nil || fabric.ValidatePublication(root, old, next, now) != nil {
		return nil, denied
	}
	if scheduled{
		blocked,e:=disruptsSessions(ctx,tx,root,prior,next,now)
		if e!=nil{return nil,e}
		if blocked{
			if _,e=tx.ExecContext(ctx,"UPDATE rx_fabric_heads SET paused=true WHERE authority=$1",[]byte(root));e!=nil{return nil,e}
			return nil,ErrDraining
		}
	}
	result, err := tx.ExecContext(ctx, `INSERT INTO rx_fabric_heads(authority,generation,parent,intent,snapshot,scheduled)
		VALUES($1,$2,$3,$4,$5,$7) ON CONFLICT(authority) DO UPDATE SET
		scheduled=EXCLUDED.scheduled, paused=false,
		generation=EXCLUDED.generation, parent=EXCLUDED.parent, intent=EXCLUDED.intent, snapshot=EXCLUDED.snapshot
		WHERE rx_fabric_heads.generation=$6`, []byte(root), generation+1, parent[:], intent[:], next, generation,req.Schedule)
	if err != nil {
		return nil, err
	}
	if n, err := result.RowsAffected(); err != nil || n != 1 {
		return nil, denied
	}
	return next, nil
}
