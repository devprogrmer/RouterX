package advisor

import "encoding/json"

// Decode only the selected adapter's final text. Provider metadata outside
// the decision is discarded and never interpreted as an instruction.
func envelope(kind string,data []byte) ([]byte,error) {
    if !UniqueJSON(data) { return nil,denied }
    type part struct {
        Text string
        Type string
        FunctionCall json.RawMessage
        Thought bool
    }
    var out struct {
        Choices []struct{
            Finish string `json:"finish_reason"`
            Message struct {
                Content,Role string
                Tools json.RawMessage `json:"tool_calls"`
                Function json.RawMessage `json:"function_call"`
                Refusal *string
            }
        }
        Stop string `json:"stop_reason"`
        Content []part
        Candidates []struct{
            FinishReason string
            Content struct{Parts []part}
        }
    }
    if json.Unmarshal(data,&out)!=nil || len(out.Content)+len(out.Candidates)+len(out.Choices)!=1 {return nil,denied}
    switch kind {
    case "anthropic":
        if len(out.Content)==1 && out.Content[0].Type=="text" && (out.Stop=="" || out.Stop=="end_turn") {
            return []byte(out.Content[0].Text),nil
        }
    case "gemini":
        if len(out.Candidates)==1 {
            c:=out.Candidates[0]
            p:=c.Content.Parts
            if len(p)==1 && !p[0].Thought && p[0].FunctionCall==nil && (c.FinishReason=="" || c.FinishReason=="STOP") {
                return []byte(p[0].Text),nil
            }
        }
    case "local","openai":
        if len(out.Choices)==1 {
            c:=out.Choices[0]
            m:=c.Message
            if (c.Finish=="" || c.Finish=="stop") && (m.Role=="" || m.Role=="assistant") && m.Tools==nil && m.Function==nil && m.Refusal==nil {
                return []byte(m.Content),nil
            }
        }
    }
    return nil,denied
}
