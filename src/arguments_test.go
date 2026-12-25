package podswap_test

import (
	"flag"
	"testing"
	"time"

	podswap "github.com/douglascdev/podswap/src"
)

func TestCommandTimeout(t *testing.T) {
	workflow := testWorkflow(t)
	for _, tt := range []struct {
		name string
		flag string
		want time.Duration
	}{
		{"default", "", 500 * time.Second},
		{"compound", "2m30s", 150 * time.Second},
		{"subsecond", "250ms", 250 * time.Millisecond},
		{"missing unit", "20", 0},
		{"zero", "0s", 0},
		{"negative", "-1s", 0},
	} {
		t.Run(tt.name, func(t *testing.T) {
			fs := flag.NewFlagSet("podswap", flag.ContinueOnError)
			input := []string{"-f", workflow}
			if tt.flag != "" {
				input = append(input, "-timeout", tt.flag)
			}
			args, err := podswap.ParseArguments(fs, input)
			if tt.want == 0 {
				if err == nil {
					t.Errorf("accepted invalid timeout %q", tt.flag)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if args.CommandTimeout != tt.want {
				t.Errorf("got %v, want %v", args.CommandTimeout, tt.want)
			}
		})
	}
}
