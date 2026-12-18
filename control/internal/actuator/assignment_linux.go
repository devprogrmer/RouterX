package actuator

import (
	"context"
	"encoding/binary"
	"io"

	"github.com/devprogrmer/RouterX/control/internal/fabric"
)

// Assignments are already signed. The frame adds a length only, so the child
// verifies the complete signed input independently on every refresh.
func WriteAssignment(w io.Writer, proof []byte) error {
	if len(proof)<=64 || len(proof)>fabric.MaxWireSet{return fabric.Invalid}
	frame:=make([]byte,2+len(proof))
	binary.BigEndian.PutUint16(frame,uint16(len(proof)))
	copy(frame[2:],proof)
	n,err:=w.Write(frame)
	if err==nil&&n!=len(frame){return io.ErrShortWrite}
	return err
}

func readAssignment(r io.Reader)([]byte,error) {
	var header [2]byte
	if _,err:=io.ReadFull(r,header[:]);err!=nil{return nil,err}
	n:=binary.BigEndian.Uint16(header[:])
	if n<=64||n>fabric.MaxWireSet{return nil,fabric.Invalid}
	proof:=make([]byte,n)
	if _,err:=io.ReadFull(r,proof);err!=nil{return nil,err}
	return proof,nil
}

func renewals(ctx context.Context, r io.Reader)<-chan []byte{
	if r==nil{return nil}
	updates:=make(chan []byte)
	go func(){
		defer close(updates)
		for{
			raw,err:=readAssignment(r)
			if err!=nil{return}
			select{
			case <-ctx.Done():return
			case updates<-raw:
			}
		}
	}()
	return updates
}
