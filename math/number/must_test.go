package number_test

import (
	"errors"
	"testing"

	"github.com/itsubaki/q/math/number"
)

func TestMust(t *testing.T) {
	if got := number.Must(42, nil); got != 42 {
		t.Errorf("Must(42, nil) = %d, want 42", got)
	}
}

func TestMust_panic(t *testing.T) {
	want := errors.New("something went wrong")

	defer func() {
		got := recover()
		if err, ok := got.(error); !ok || !errors.Is(err, want) {
			t.Errorf("Must(-1, err) recovered %v, want %v", got, want)
		}
	}()

	number.Must(-1, want)
}
