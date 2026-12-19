package main

import (
    "fmt"
    "testing"
)

func TestGameExtension(t *testing.T){
    proof:=func(fields string)[]byte{
        return append(append(make([]byte,32),fields...),make([]byte,64)...)
    }
    for _,mode:=range []string{"udp","tcp","tls","adaptive","redundant","dtls","exit-tcp"}{
        t.Run(mode,func(t *testing.T){
            makeProof:=func(end int)[]byte{return proof(fmt.Sprintf("routerx/game/1 %s 192.0.2.1:99 %d",mode,end))}
            old,next:=makeProof(200),makeProof(300)
            if gameExtension(old,next,199)!=(mode!="dtls" && mode!="exit-tcp") ||
                gameExtension(old,next,200) || gameExtension(next,old,199) ||
                gameExtension(old,old,199){t.Fatal("incorrect renewal boundary")}
            next[0]=1
            if gameExtension(old,next,199){t.Fatal("renewal changed peer")}
        })
    }
    old:=proof("routerx/game/2 adaptive 192.0.2.1:99 200 65 9")
    if !gameExtension(old,proof("routerx/game/2 adaptive 192.0.2.1:99 300 65 9"),199) ||
        gameExtension(old,proof("routerx/game/2 adaptive 192.0.2.1:99 300 65 10"),199){
        t.Fatal("adaptive revision not fenced")
    }
}
