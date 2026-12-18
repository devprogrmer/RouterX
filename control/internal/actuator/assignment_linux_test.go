package actuator

import (
	"bytes"
	"testing"
)

func TestLeaseFrames(t *testing.T){
	var stream bytes.Buffer
	for _,size:=range []int{64,16385}{
		if WriteAssignment(&stream,make([]byte,size))==nil || stream.Len()!=0{t.Fatal("illegal frame accepted")}
	}
	for _,size:=range []int{65,2048,16384}{
		if err:=WriteAssignment(&stream,bytes.Repeat([]byte{7},size));err!=nil{t.Fatal(err)}
	}
	for _,size:=range []int{65,2048,16384}{
		b,e:=readAssignment(&stream)
		if e!=nil || !bytes.Equal(b,bytes.Repeat([]byte{7},size)){t.Fatal("frame boundary lost")}
	}
	for _,bad:=range [][]byte{nil,{1},{0,64},{8,1},{0,90,1,2}}{
		if data,e:=readAssignment(bytes.NewReader(bad));e==nil || data!=nil{t.Fatal("accepted invalid frame")}
	}
}
