package provider

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
)

// searchServer answers with one web search (two cited results) and a text that cites a page; a second call
// is never needed.
func searchServer(stream bool, bodies *[]map[string]any) *httptest.Server {
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var b map[string]any
		json.NewDecoder(r.Body).Decode(&b)
		*bodies = append(*bodies, b)
		if !stream {
			fmt.Fprint(w, `{"content":[{"type":"server_tool_use","id":"s1","name":"web_search","input":{"query":"q"}},`+
				`{"type":"web_search_tool_result","tool_use_id":"s1","content":[{"type":"web_search_result","url":"https://x.test/a","title":"A","encrypted_content":"e"}]},`+
				`{"type":"text","text":"Go north.","citations":[{"type":"web_search_result_location","url":"https://www.wowhead.com/forever/zone=1","title":"Zone"},{"url":"https://www.wowhead.com/forever/zone=1","title":"Zone"}]}],`+
				`"usage":{"input_tokens":10,"output_tokens":5}}`)
			return
		}
		sse(w, "event: message_start\ndata: {\"type\":\"message_start\",\"message\":{\"usage\":{\"input_tokens\":10,\"output_tokens\":1}}}\n\n",
			"event: content_block_start\ndata: {\"type\":\"content_block_start\",\"index\":0,\"content_block\":{\"type\":\"server_tool_use\",\"id\":\"s1\",\"name\":\"web_search\",\"input\":{}}}\n\n",
			"event: content_block_delta\ndata: {\"type\":\"content_block_delta\",\"index\":0,\"delta\":{\"type\":\"input_json_delta\",\"partial_json\":\"{\\\"query\\\":\\\"q\\\"}\"}}\n\n",
			"event: content_block_stop\ndata: {\"type\":\"content_block_stop\",\"index\":0}\n\n",
			"event: content_block_start\ndata: {\"type\":\"content_block_start\",\"index\":1,\"content_block\":{\"type\":\"web_search_tool_result\",\"tool_use_id\":\"s1\",\"content\":[]}}\n\n",
			"event: content_block_stop\ndata: {\"type\":\"content_block_stop\",\"index\":1}\n\n",
			"event: content_block_delta\ndata: {\"type\":\"content_block_delta\",\"index\":2,\"delta\":{\"type\":\"text_delta\",\"text\":\"Go north.\"}}\n\n",
			"event: content_block_delta\ndata: {\"type\":\"content_block_delta\",\"index\":2,\"delta\":{\"type\":\"citations_delta\",\"citation\":{\"url\":\"https://www.wowhead.com/forever/zone=1\",\"title\":\"Zone\"}}}\n\n",
			"event: message_delta\ndata: {\"type\":\"message_delta\",\"usage\":{\"output_tokens\":5}}\n\n")
	}))
}

func TestAnthropicWebSearchTool(t *testing.T) {
	for _, stream := range []bool{false, true} {
		t.Run(fmt.Sprint("stream=", stream), func(t *testing.T) {
			var bodies []map[string]any
			srv := searchServer(stream, &bodies)
			defer srv.Close()
			var searches int
			var cites []Cite
			l := Loop{Adapter: Anthropic{Endpoint{BaseURL: srv.URL + "/v1", Key: secret}}, Model: "m", Prompt: "p", Stream: stream,
				WebSearch: &WebSearch{MaxUses: 3}, OnWeb: func(n int, cs []Cite) { searches += n; cites = append(cites, cs...) }}
			text, _, err := l.Run(context.Background())
			if err != nil || text != "Go north." {
				t.Fatalf("text %q err %v", text, err)
			}
			tool := bodies[0]["tools"].([]any)[0].(map[string]any)
			if tool["type"] != webSearchType || tool["max_uses"] != float64(3) || tool["name"] != "web_search" {
				t.Errorf("tool %v", tool)
			}
			if searches != 1 || len(cites) != 1 || cites[0].URL != "https://www.wowhead.com/forever/zone=1" {
				t.Errorf("searches %d cites %v", searches, cites)
			}
		})
	}
}

func TestNoWebSearchToolUnlessAsked(t *testing.T) {
	if _, ok := (Anthropic{}).body(Request{Model: "m"})["tools"]; ok {
		t.Error("a request without WebSearch carried tools")
	}
}
