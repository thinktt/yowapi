package models

import (
	"testing"

	"github.com/gin-gonic/gin/binding"
)

func TestMoveReqBinding(t *testing.T) {
	tests := []struct {
		name    string
		fields  string
		wantErr bool
	}{
		{name: "omitted"},
		{name: "zero", fields: `,"clockTime":0,"stopId":0`},
		{name: "positive", fields: `,"clockTime":9483,"stopId":931423`},
		{name: "negative clock", fields: `,"clockTime":-1`, wantErr: true},
		{name: "negative stop ID", fields: `,"stopId":-1`, wantErr: true},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			body := `{"gameId":"gate1","cmpName":"T.C.","moves":["e2e4"]` + test.fields + "}"
			var req MoveReq
			err := binding.JSON.BindBody([]byte(body), &req)
			if (err != nil) != test.wantErr {
				t.Fatalf("binding error = %v, want error: %t", err, test.wantErr)
			}
		})
	}
}
