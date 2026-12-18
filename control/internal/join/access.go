package join

import (
	"bytes"
	"context"
	"crypto/x509"
	"database/sql"
	"time"

	"github.com/devprogrmer/RouterX/control/internal/fabric"
)

type reader interface {
	QueryContext(context.Context, string, ...any) (*sql.Rows, error)
}

// AuthorizeSync takes a verified snapshot and checks its local adjacency in
// one primary read. A nil leaf is only for internal seat reservations.
func AuthorizeSync(ctx context.Context, db reader, plan fabric.Snapshot, local string, leaf *x509.Certificate) error {
	if !plan.Enrolled {
		return nil
	}
	required := map[string]bool{local: true}
	for _, edge := range plan.Edges {
		switch local {
		case edge.From:
			required[edge.To] = true
		case edge.To:
			required[edge.From] = true
		}
	}
	if len(required) > fabric.MaxManagedPeers+1 {
		return denied
	}
	var ids []string
	keys := make(map[string][32]byte)
	wire := make(map[string][32]byte)
	for _, node := range plan.Nodes {
		if required[node.ID] {
			ids = append(ids, node.ID)
			keys[node.ID] = node.PublicKey
			if raw := plan.Sets[node.ID]; raw != nil {
				leases := fabric.AssignedLeases(raw)
				if len(leases) == 0 {
					return denied
				}
				wire[node.ID] = leases[0].LocalKey
			}
		}
	}
	for _, pair := range plan.Wires {
		if pair.Edge.From == local || pair.Edge.To == local {
			leases := fabric.AssignedLeases(pair.Forward)
			if len(leases) != 1 {
				return denied
			}
			wire[pair.Edge.From] = leases[0].LocalKey
			wire[pair.Edge.To] = leases[0].PeerKey
		}
	}
	rows, err := db.QueryContext(ctx, `SELECT node,public_key,wire_key,current_leaf FROM rx_enrollment
		WHERE node=ANY($1::text[]) AND current_leaf IS NOT NULL AND used IS NOT NULL
		AND valid_until>clock_timestamp() AND valid_until >= $2`, ids, time.Unix(plan.Expires, 0))
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var id string
		var public, wg, der []byte
		if err := rows.Scan(&id, &public, &wg, &der); err != nil {
			return err
		}
		if !required[id] || len(public) != 32 || keys[id] != [32]byte(public) ||
			len(ids) > 1 && (len(wg) != 32 || wire[id] != [32]byte(wg)) ||
			(id == local && leaf != nil && (!bytes.Equal(der, leaf.Raw) || !time.Now().Before(leaf.NotAfter))) {
			return denied
		}
		delete(required, id)
	}
	if err := rows.Err(); err != nil {
		return err
	}
	if len(required) != 0 {
		return denied
	}
	return nil
}
