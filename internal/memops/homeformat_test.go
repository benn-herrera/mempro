package memops

import (
	"errors"
	"strings"
	"testing"
)

func TestGateHomeFormat(t *testing.T) {
	tests := []struct {
		name       string
		found      bool
		onDisk     int
		current    int
		allowNewer bool
		want       HomeFormatDecision
		wantErr    error
	}{
		{
			name:    "no store gives a zero decision",
			found:   false,
			current: 1,
			want:    HomeFormatDecision{},
		},
		{
			name:    "matching format proceeds",
			found:   true,
			onDisk:  1,
			current: 1,
			want:    HomeFormatDecision{Format: 1},
		},
		{
			name:    "newer home is refused",
			found:   true,
			onDisk:  2,
			current: 1,
			wantErr: ErrHomeFormatNewer,
		},
		{
			name:       "newer home passes under allow-newer, flagged",
			found:      true,
			onDisk:     2,
			current:    1,
			allowNewer: true,
			want:       HomeFormatDecision{Format: 2, NewerAccepted: true},
		},
		{
			name:    "older home is refused",
			found:   true,
			onDisk:  1,
			current: 2,
			wantErr: ErrHomeFormatOlder,
		},
		{
			name:       "older home is refused under allow-newer too",
			found:      true,
			onDisk:     1,
			current:    2,
			allowNewer: true,
			wantErr:    ErrHomeFormatOlder,
		},
		{
			name:    "zero on-disk format is nonsense",
			found:   true,
			onDisk:  0,
			current: 1,
			wantErr: ErrHomeFormatInvalid,
		},
		{
			name:    "negative on-disk format is nonsense",
			found:   true,
			onDisk:  -3,
			current: 1,
			wantErr: ErrHomeFormatInvalid,
		},
		{
			name:    "nonsense current format is a caller bug",
			found:   true,
			onDisk:  1,
			current: 0,
			wantErr: ErrHomeFormatInvalid,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := GateHomeFormat(tc.found, tc.onDisk, tc.current, tc.allowNewer)
			if tc.wantErr != nil {
				if !errors.Is(err, tc.wantErr) {
					t.Fatalf("GateHomeFormat error = %v, want %v", err, tc.wantErr)
				}
				if got != (HomeFormatDecision{}) {
					t.Errorf("refused gate returned a non-zero decision: %+v", got)
				}
				return
			}
			if err != nil {
				t.Fatalf("GateHomeFormat: unexpected error: %v", err)
			}
			if got != tc.want {
				t.Errorf("GateHomeFormat = %+v, want %+v", got, tc.want)
			}
		})
	}
}

// TestGateHomeFormatNewerErrorNamesBothNumbers: the refusal has to be
// actionable — a user seeing it must learn which revision their home is
// and which one their binary speaks.
func TestGateHomeFormatNewerErrorNamesBothNumbers(t *testing.T) {
	_, err := GateHomeFormat(true, 7, 3, false)
	if err == nil {
		t.Fatal("expected refusal")
	}
	msg := err.Error()
	for _, want := range []string{"7", "3", "newer mempro"} {
		if !strings.Contains(msg, want) {
			t.Errorf("refusal message %q does not mention %q", msg, want)
		}
	}
}

// TestGateHomeFormatOlderErrorNamesBothNumbers fails on a refusal of an
// older home that names neither revision.
func TestGateHomeFormatOlderErrorNamesBothNumbers(t *testing.T) {
	_, err := GateHomeFormat(true, 3, 7, false)
	if err == nil {
		t.Fatal("expected refusal")
	}
	msg := err.Error()
	for _, want := range []string{"3", "7"} {
		if !strings.Contains(msg, want) {
			t.Errorf("refusal message %q does not mention %q", msg, want)
		}
	}
}
