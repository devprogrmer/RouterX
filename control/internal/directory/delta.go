// A delta transports reference metadata only. Digests detect stale inputs
// and incomplete transfers. They confer no trust or routing authority.
package directory

import (
    "bytes"
    "crypto/sha256"
    "encoding/hex"
    "encoding/json"
)

type changes struct {
    Base, Target string
    Remove []string
    Put []Entry
}

func digest(data []byte) string {
    sum:=sha256.Sum256(bytes.TrimSpace(data))
    return hex.EncodeToString(sum[:])
}

// Delta canonicalizes the target order by stable ID. A base digest binds
// even the original row order so a stale writer cannot discard local edits.
func Delta(base, next []byte) ([]byte,error) {
    before,err:=Load(base)
    if err!=nil { return nil,err }
    after,err:=Load(next)
    if err!=nil { return nil,err }
    canonical,err:=json.Marshal(after.rows)
    if err!=nil { return nil,err }
    patch:=changes{Base:digest(base),Target:digest(canonical)}
    old:=make(map[string]*Entry,len(before.rows))
    for i,r:=range before.rows { old[r.Game]=&before.rows[i] }
    for _,r:=range after.rows {
        if prior:=old[r.Game];prior==nil || *prior!=r { patch.Put=append(patch.Put,r) }
        delete(old,r.Game)
    }
    for _,r:=range before.rows {
        if old[r.Game]!=nil { patch.Remove=append(patch.Remove,r.Game) }
    }
    data,err:=json.Marshal(patch)
    if err!=nil || len(data)>MaxBytes { return nil,invalid }
    return data,nil
}

func Apply(base, data []byte) ([]byte,error) {
    data=bytes.TrimSpace(data)
    if len(data)>MaxBytes || len(base)>MaxBytes { return nil,invalid }
    var raw struct {
        Base, Target string
        Remove, Put json.RawMessage
    }
    if json.Unmarshal(data,&raw)!=nil || raw.Base!=digest(base) { return nil,invalid }
    patch:=changes{Base:raw.Base,Target:raw.Target}
    if !bytes.Equal(raw.Put,[]byte("null")) {
        additions,err:=Load(raw.Put)
        if err!=nil { return nil,err }
        patch.Put=additions.rows
    }
    if !bytes.Equal(raw.Remove,[]byte("null")) {
        dec:=json.NewDecoder(bytes.NewReader(raw.Remove))
        if token,err:=dec.Token();err!=nil || token!=json.Delim('[') { return nil,invalid }
        for dec.More() {
            var game string
            if len(patch.Remove)>=MaxBytes/64 || dec.Decode(&game)!=nil || !id.MatchString(game) { return nil,invalid }
            patch.Remove=append(patch.Remove,game)
        }
    }
    canonical,err:=json.Marshal(patch)
    if err!=nil || !bytes.Equal(canonical,data) { return nil,invalid }
    d,err:=Load(base)
    if err!=nil { return nil,err }
    rows:=make(map[string]*Entry,len(d.rows))
    for i,r:=range d.rows { rows[r.Game]=&d.rows[i] }
    seen:=map[string]bool{}
    for _,id:=range patch.Remove {
        if rows[id]==nil { return nil,invalid }
        delete(rows,id)
        seen[id]=true
    }
    for i,r:=range patch.Put {
        if seen[r.Game] { return nil,invalid }
        rows[r.Game]=&patch.Put[i]
        seen[r.Game]=true
    }
    out:=make([]Entry,0,len(rows))
    for _,r:=range rows { out=append(out,*r) }
    sortRows(out)
    result,err:=json.Marshal(out)
    if err!=nil || len(result)>MaxBytes || digest(result)!=patch.Target { return nil,invalid }
    if _,err=Load(result);err!=nil { return nil,err }
    return result,nil
}
