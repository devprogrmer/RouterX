// One synchronization pass. Output describes requested changes, not established tunnels.
package main

import (
	"context"
	"github.com/devprogrmer/RouterX/control/internal/syncer"
	"log"
	"os"
)

func main() {
	if len(os.Args) != 6 {
		log.Fatal("usage: routerx-node-agent CREDENTIAL_DIR PRIVATE_STATE NODE_ID CONTROL_ADDR TLS_NAME")
	}
	p, err := syncer.Pull(context.Background(), os.Args[1], os.Args[2], os.Args[3], os.Args[4], os.Args[5], nil)
	if err != nil {
		log.Fatal(err)
	}
	log.Printf("accepted generation=%d expires=%d requested_links=%d", p.Next.Generation, p.Until, len(p.Establish))
}
