package modifiers

import (
	"context"
	"reflect"
	"testing"
)

func TestIntegerBounds(t *testing.T) {
	tests := []struct {
		name      string
		initial   interface{}
		param     string
		want      interface{}
		wantError bool
	}{
		{"int8 overflow", int8(7), "128", int8(7), true},
		{"int8 underflow", int8(7), "-129", int8(7), true},
		{"int16 overflow", int16(7), "32768", int16(7), true},
		{"uint8 overflow", uint8(7), "256", uint8(7), true},
		{"negative unsigned", uint64(7), "-1", uint64(7), true},
		{"uint64 maximum", uint64(0), "18446744073709551615", ^uint64(0), false},
		{"int64 maximum", int64(0), "9223372036854775807", int64(1<<63 - 1), false},
		{"int8 minimum", int8(0), "-128", int8(-128), false},
		{"uint8 maximum", uint8(0), "255", uint8(255), false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			field := reflect.New(reflect.TypeOf(tc.initial))
			field.Elem().Set(reflect.ValueOf(tc.initial))
			err := New().Field(context.Background(), field.Interface(), "set="+tc.param)
			if (err != nil) != tc.wantError {
				t.Fatalf("error = %v, want error %v", err, tc.wantError)
			}
			if got := field.Elem().Interface(); !reflect.DeepEqual(got, tc.want) {
				t.Errorf("value = %v, want %v", got, tc.want)
			}
		})
	}
}
