// Package syncer distributes signed Fabric snapshots over mutually authenticated gRPC.
package syncer

import (
 "github.com/devprogrmer/RouterX/control/internal/observe"
 "github.com/devprogrmer/RouterX/control/internal/transport"
	"context"
	"crypto/ed25519"
	"crypto/sha256"
	"crypto/tls"
	"crypto/x509"
	"database/sql"
	"encoding/json"
	"errors"
	"log/slog"
	"net"
	"os"
	"path/filepath"
	"strings"
	"time"

	pb "github.com/devprogrmer/RouterX/control/api/routerx/v1"
	"github.com/devprogrmer/RouterX/control/internal/fabric"
 "github.com/devprogrmer/RouterX/control/internal/join"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/peer"
	"google.golang.org/grpc/status"
	_ "github.com/jackc/pgx/v5/stdlib"
)

type identity struct {
	tls  *tls.Config
	root ed25519.PublicKey
	key  [32]byte
}

func load(dir string) (identity, error) {return loadState(dir,"")}
func loadState(dir,state string) (identity, error) {
	read := func(name string) ([]byte, error) { return os.ReadFile(filepath.Join(dir, name)) }
	root, err := read("fabric.pub")
	if err != nil || len(root) != 32 {
		return identity{}, errors.New("invalid trust anchor")
	}
	ca, err := read("trust.der")
	if err != nil {
		return identity{}, err
	}
	issuer, err := x509.ParseCertificate(ca)
	if err != nil {
		return identity{}, err
	}
	roots := x509.NewCertPool()
	roots.AddCert(issuer)
	cert, err := join.Pair(dir,state)
	if err != nil {
		return identity{}, err
	}
	leaf, err := x509.ParseCertificate(cert.Certificate[0])
	if err != nil {
		return identity{}, err
	}
	cfg := &tls.Config{Certificates: []tls.Certificate{cert}, RootCAs: roots, ClientCAs: roots, MinVersion: tls.VersionTLS13}
	return identity{cfg, root, sha256.Sum256(leaf.RawSubjectPublicKeyInfo)}, nil
}

type service struct {
	pb.UnimplementedFabricServer
	auto *Auto
	pairs *pairRegistry
	db *sql.DB
	dir  string
	root ed25519.PublicKey
}

func (s *service) Sync(ctx context.Context, r *pb.NodeReport) (reply *pb.Assignment, resultErr error) {
	remote, ok := peer.FromContext(ctx)
	if !ok {
		return nil, status.Error(codes.Unauthenticated, "missing peer")
	}
	auth, ok := remote.AuthInfo.(credentials.TLSInfo)
	if !ok || len(auth.State.VerifiedChains) == 0 || len(auth.State.VerifiedChains[0]) == 0 {
		return nil, status.Error(codes.Unauthenticated, "missing verified peer")
	}
	leaf := auth.State.VerifiedChains[0][0]
	if !time.Now().Before(leaf.NotAfter) {
		return nil, status.Error(codes.Unauthenticated, "expired identity")
	}
	key := sha256.Sum256(leaf.RawSubjectPublicKeyInfo)
 ctx=observe.Remote(ctx,metadata.ValueFromIncomingContext(ctx,"traceparent"))
 ctx,finish:=observe.Start(ctx,observe.Controller)
 defer func(){finish(resultErr==nil)}()
	blob, err := fabric.ReadSnapshot(s.dir)
	if err != nil {
		return nil, status.Error(codes.Unavailable, "snapshot unavailable")
	}
 _,reconciled:=observe.Start(ctx,observe.Reconcile)
	plan, err := fabric.Reconcile(s.root, blob, r.GetNodeId(), key, fabric.Fence{}, nil, time.Now())
 reconciled(err==nil)
 if err != nil {
		return nil, status.Error(codes.PermissionDenied, "assignment denied")
	}
	var snapshot fabric.Snapshot
	if json.Unmarshal(blob[:len(blob)-64], &snapshot) != nil || snapshot.Enrolled != (s.db != nil) {
		return nil, status.Error(codes.PermissionDenied, "enrollment policy mismatch")
	}
	if snapshot.Enrolled {
		check, cancel := context.WithTimeout(ctx, 2*time.Second)
		defer cancel()
		if join.AuthorizeSync(check, s.db, snapshot, r.GetNodeId(), leaf) != nil {
			return nil, status.Error(codes.PermissionDenied, "inactive adjacency")
		}
	}
	// A node cannot use a version claim to bypass identity or topology checks.
 if transport.FabricSet(r.GetCapabilities(),len(plan.Wire)>0,plan.WireIPv6,plan.ManagedSet)!=transport.Compatible {
  return nil,status.Error(codes.FailedPrecondition,"incompatible transport profile")
 }
	if inventory := transport.CheckInventory(r.GetPairCapabilities()); inventory != transport.Compatible && inventory != transport.Missing {
		return nil, status.Error(codes.FailedPrecondition, "invalid pair inventory")
	}
	if ids := metadata.ValueFromIncomingContext(ctx, pairHeader); len(ids) != 0 {
		if !snapshot.Enrolled || len(ids) != 1 || len(ids[0]) != 32 || s.pairs == nil ||
			s.pairs.attach(ctx, ids[0], leaf, r, plan.Next) != nil {
			return nil, status.Error(codes.PermissionDenied, "pair authorization denied")
		}
		// Never deliver an obsolete snapshot after a waiting session.
		return &pb.Assignment{}, nil
	}
	if snapshot.Enrolled && s.auto != nil {
		s.auto.observe(r,plan.Next,sha256.Sum256(leaf.Raw),time.Unix(snapshot.Expires,0))
	}
	return &pb.Assignment{SignedSnapshot: blob, RetryAfterSeconds: 30}, nil
}

type Controller struct {
	*grpc.Server
	Auto *Auto
	db *sql.DB
	pairs *pairRegistry
}

func (c *Controller) Stop() {
	if c.Auto!=nil { c.Auto.close() }
	c.pairs.stop()
	c.Server.Stop()
	if c.db != nil {
		c.db.Close()
	}
}

func Server(dir string) (*Controller, error) {
	id, err := load(dir)
	if err != nil {
		return nil, err
	}
	id.tls.ClientAuth = tls.RequireAndVerifyClientCert
	var db *sql.DB
	raw, err := os.ReadFile(filepath.Join(dir, "enrollment.database"))
	if err == nil {
		if len(raw) > 4096 || strings.TrimSpace(string(raw)) == "" {
			return nil, errors.New("invalid enrollment database")
		}
		db, err = sql.Open("pgx", strings.TrimSpace(string(raw)))
		if err != nil {
			return nil, errors.New("invalid enrollment database")
		}
		db.SetMaxOpenConns(8)
		db.SetMaxIdleConns(2)
		db.SetConnMaxLifetime(15*time.Minute)
	} else if !errors.Is(err, os.ErrNotExist) {
		return nil, err
	}
	server := grpc.NewServer(grpc.Creds(credentials.NewTLS(id.tls)), grpc.MaxRecvMsgSize(8192), grpc.MaxConcurrentStreams(8), grpc.ConnectionTimeout(5*time.Second))
	if os.Getenv("ROUTERX_LIVE_PLAN") == "1" {
		dir = "/run/routerx-control-plans"
	}
	svc := &service{dir: dir, root: id.root, db: db}
	svc.pairs = &pairRegistry{jobs: make(map[string]*pairState), service: svc, audit: slog.Default()}
	pb.RegisterFabricServer(server, svc)
	c:=&Controller{Server: server, db: db, pairs: svc.pairs}
	if db!=nil {
		c.Auto=newAuto(c)
		svc.auto=c.Auto
	}
	return c,nil
}

func Pull(ctx context.Context, dir, state, node, address, serverName string, links []fabric.Link) (fabric.Plan, error) {
	return pull(ctx, dir, state, node, address, serverName, links,
		[]string{transport.Plan, transport.Wire, transport.WireIPv6, transport.ManagedSet}, transport.WireInventory()...)
}

func pull(ctx context.Context, dir, state, node, address, serverName string, links []fabric.Link, capabilities []string, inventory ...*pb.PairCapability) (fabric.Plan, error) {
 id, err := loadState(dir,state)
	if err != nil {
		return fabric.Plan{}, err
	}
	if _, _, err = net.SplitHostPort(address); err != nil || serverName == "" {
		return fabric.Plan{}, errors.New("invalid control address")
	}
	id.tls.ServerName = serverName
	conn, err := grpc.NewClient("passthrough:///"+address, grpc.WithTransportCredentials(credentials.NewTLS(id.tls)), grpc.WithDisableRetry())
	if err != nil {
		return fabric.Plan{}, err
	}
	defer conn.Close()
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	report := &pb.NodeReport{NodeId: node, Capabilities: capabilities, PairCapabilities: inventory}
 ctx,finish:=observe.Start(ctx,observe.Sync)
 if header:=observe.Header(ctx);header!=""{ctx=metadata.AppendToOutgoingContext(ctx,"traceparent",header)}
	result, err := pb.NewFabricClient(conn).Sync(ctx, report, grpc.MaxCallRecvMsgSize((1<<20)+64))
 finish(err==nil)
	if err != nil {
		return fabric.Plan{}, err
	}
 _,applied:=observe.Start(ctx,observe.Apply)
 plan,err:=fabric.Apply(state,id.root,result.SignedSnapshot,node,id.key,links,time.Now())
 applied(err==nil)
 return plan,err
}
