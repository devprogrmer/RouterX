// Package directory handles public reference data only. Nothing here can
// construct a policy, approve a build or select an endpoint.
package directory

import (
    "bytes"
    "encoding/json"
    "errors"
    "math/bits"
    "regexp"
    "slices"
    "strings"
    "unicode"
    "unicode/utf8"
)

const MaxBytes = 32 << 20

type Entry struct {
    Game, Name, Persian, Alias, Developer, Publisher, Windows, Android string
}
type Directory struct {
    rows []Entry
    keys []string
    platforms map[string][]int
    grams []uint64
    words int
}
type Page struct {
    Routable bool
    Total int
    Items []Entry
}

var invalid = errors.New("invalid reference directory or query")
var id = regexp.MustCompile(`^[a-z0-9][a-z0-9._-]{0,62}$`)
var windows = regexp.MustCompile(`^https://(store\.steampowered\.com/app/[1-9][0-9]*/|store\.epicgames\.com/en-US/p/[a-z0-9-]+|(playvalorant|www\.leagueoflegends)\.com/en-us/)$`)
var android = regexp.MustCompile(`^https://play\.google\.com/store/apps/details\?id=[a-zA-Z][a-zA-Z0-9_]*(\.[a-zA-Z][a-zA-Z0-9_]*)+$`)
var variants = strings.NewReplacer("ك","ک","ي","ی","ى","ی","‌"," ")

func fold(s string) string {
    return strings.Join(strings.Fields(variants.Replace(strings.ToLower(s)))," ")
}

func clean(s string) bool {
    return len(s)<=256 && utf8.ValidString(s) && strings.IndexFunc(s,func(r rune) bool {
        return r==utf8.RuneError || (!unicode.IsPrint(r) && r!='\u200c')
    })<0
}

func sortRows(rows []Entry) {
    slices.SortFunc(rows,func(a,b Entry)int{return strings.Compare(a.Game,b.Game)})
}

// Load accepts canonical JSON only, including field order. Reject duplicate
// keys and unknown fields before publishing a complete immutable snapshot.
func Load(raw []byte) (*Directory,error) {
    // Reject huge arrays of nulls or empty objects before allocating a large
    // []Entry. Every canonical row must start with exactly this prefix.
    raw=bytes.TrimSpace(raw)
    if len(raw)>MaxBytes || !bytes.HasPrefix(raw,[]byte(`[{"Game":`)) { return nil,invalid }
    // The comma and unescaped quote cannot occur together inside a JSON
    // string. Bound the hint even for invalid input before reserving space.
    hint:=1+bytes.Count(raw,[]byte(`},{"Game":`))
    if hint>len(raw)/64 { return nil,invalid }
    rows:=make([]Entry,0,hint)
    dec:=json.NewDecoder(bytes.NewReader(raw))
    if _,err:=dec.Token();err!=nil { return nil,invalid }
    for dec.More() {
        var row Entry
        if err:=dec.Decode(&row);err!=nil || row.Game=="" || len(rows)>=hint { return nil,invalid }
        rows=append(rows,row)
    }
    if len(rows)==0 { return nil,invalid }
    encoded,err:=json.Marshal(rows)
    if err!=nil || !bytes.Equal(bytes.TrimSpace(raw),encoded) { return nil,invalid }
    sortRows(rows)
    d:=&Directory{rows:rows,keys:make([]string,len(rows)),platforms:map[string][]int{"":nil,"windows":nil,"android":nil}}
    d.platforms[""]=make([]int,0,len(rows))
    seen:=make(map[string]bool,2*len(rows))
    for i,r:=range rows {
        if !id.MatchString(r.Game) || i>0 && rows[i-1].Game==r.Game || r.Windows=="" && r.Android=="" { return nil,invalid }
        for _,v:=range []string{r.Name,r.Persian,r.Publisher} {
            if !clean(v) || strings.Trim(v,"‌ ")=="" || strings.TrimSpace(v)!=v { return nil,invalid }
        }
        name:=fold(r.Name)
        if !clean(r.Developer) || !clean(r.Alias) || name=="" || seen[name] { return nil,invalid }
        seen[name]=true
        for platform,source:=range map[string]string{"windows":r.Windows,"android":r.Android} {
            if source=="" { continue }
            if len(source)>320 || seen[source] || platform=="windows" && !windows.MatchString(source) ||
                platform=="android" && !android.MatchString(source) { return nil,invalid }
            seen[source]=true
            d.platforms[platform]=append(d.platforms[platform],i)
        }
        d.platforms[""]=append(d.platforms[""],i)
        d.keys[i]=fold(strings.Join([]string{r.Game,r.Name,r.Persian,r.Alias,r.Developer,r.Publisher}," "))
    }
    // At most 64 bytes per row plus one partial word per bucket. Small
    // directories cost less to scan. Buckets only reject impossible matches.
    if len(rows)>=512 {
        d.words=(len(rows)+63)/64
        d.grams=make([]uint64,512*d.words)
        for i,key:=range d.keys {
            for j:=2;j<len(key);j++ {
                d.grams[gram(key,j)*d.words+i/64] |= uint64(1)<<(i%64)
            }
        }
    }
    return d,nil
}

func gram(s string,end int) int {
    return (int(s[end-2])*961+int(s[end-1])*31+int(s[end]))&511
}

func (d *Directory) Search(query,platform string,offset,limit int) (Page,error) {
    indices,ok:=d.platforms[platform]
    if !ok || offset<0 || limit<1 || limit>100 || !clean(query) { return Page{},invalid }
    q:=fold(query)
    p:=Page{Items:make([]Entry,0,min(limit,len(indices)))}
    if q=="" {
        p.Total=len(indices)
        start:=min(offset,p.Total)
        for _,i:=range indices[start:min(start+limit,p.Total)] { p.Items=append(p.Items,d.rows[i]) }
        return p,nil
    }
    if d.words>0 && len(q)>=3 && len(indices)>d.words {
        for w:=0;w<d.words;w++ {
            mask:=d.grams[gram(q,len(q)-1)*d.words+w]
            for j:=2;j<len(q)-1 && mask!=0;j++ {
                mask &= d.grams[gram(q,j)*d.words+w]
            }
            for ;mask!=0;mask &= mask-1 {
                i:=w*64+bits.TrailingZeros64(mask)
                r:=&d.rows[i]
                if platform=="windows" && r.Windows=="" || platform=="android" && r.Android=="" { continue }
                if strings.Contains(d.keys[i],q) {
                    if p.Total>=offset && len(p.Items)<limit { p.Items=append(p.Items,*r) }
                    p.Total++
                }
            }
        }
        return p,nil
    }
    for _,i:=range indices {
        if strings.Contains(d.keys[i],q) {
            if p.Total>=offset && len(p.Items)<limit { p.Items=append(p.Items,d.rows[i]) }
            p.Total++
        }
    }
    return p,nil
}
