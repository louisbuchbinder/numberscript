package wasmnumberscript

import (
	"strings"
	"testing"

	"github.com/louisbuchbinder/core/wasm"
	"github.com/stretchr/testify/assert"
)

// fakeValue is a minimal wasm.Value implementation whose String() returns
// the wrapped string; any other method will nil deref if it is ever called.
type fakeValue struct {
	wasm.Value
	str string
}

func (v fakeValue) String() string { return v.str }

var _ wasm.Value = fakeValue{}

func TestRun(t *testing.T) {
	testCases := []struct {
		name   string
		source string
		expect string
	}{
		{
			name:   "empty program",
			source: "",
			expect: "",
		},
		{
			name:   "print zero",
			source: "48π",
			expect: "0",
		},
		{
			name:   "print a",
			source: "97π",
			expect: "a",
		},
		{
			name:   "hello world",
			source: ">10>33>100>108>114>111>87>32>111>108>108>101>72(π<)",
			expect: "Hello World!\n",
		},
		{
			name:   "comments are ignored",
			source: "= this is a comment\n97π",
			expect: "a",
		},
		{
			name:   "conditional truthy",
			source: "1?64π,97π.",
			expect: "A",
		},
		{
			name:   "conditional falsy",
			source: "0?64π,97π.",
			expect: "a",
		},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(tt *testing.T) {
			output, err := Run(tc.source)
			assert.Nil(tt, err)
			assert.Equal(tt, tc.expect, output)
		})
	}
}

func TestRunErrors(t *testing.T) {
	testCases := []struct {
		name   string
		source string
		expect string
	}{
		{
			name:   "unexpected character",
			source: "!",
			expect: "unexpected char",
		},
		{
			name:   "unbalanced loop",
			source: "(48π",
			expect: "expected balanced expression",
		},
		{
			name:   "truncated operator does not panic",
			source: "+",
			expect: "numberscript:",
		},
		{
			name:   "infinite loop is stopped by the execution limit",
			source: "1()",
			expect: "execution limit exceeded",
		},
		{
			name:   "stack underflow",
			source: "<π",
			expect: "stack underflow",
		},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(tt *testing.T) {
			_, err := Run(tc.source)
			assert.NotNil(tt, err)
			if err != nil {
				assert.Contains(tt, err.Error(), tc.expect)
			}
		})
	}
}

// TestRunRecoversPanics guards the browser runtime: a panic escaping Run
// would terminate the go wasm vm and break the page for every subsequent
// execution.
func TestRunRecoversPanics(t *testing.T) {
	sources := []string{
		"+", "-", "*", "/", "%",
		"?x", "?,", "48π+", "(", ")",
		"+<", "-<", "/<", "%<",
	}
	for _, src := range sources {
		t.Run(src, func(tt *testing.T) {
			assert.NotPanics(tt, func() {
				_, _ = Run(src)
			})
		})
	}
}

func TestExec(t *testing.T) {
	t.Run("no args", func(tt *testing.T) {
		assert.Nil(tt, Exec(nil))
	})
	t.Run("success", func(tt *testing.T) {
		assert.Equal(tt, "0", Exec([]wasm.Value{fakeValue{str: "48π"}}))
	})
	t.Run("error", func(tt *testing.T) {
		result := Exec([]wasm.Value{fakeValue{str: "!"}})
		err, ok := result.(error)
		assert.True(tt, ok)
		if ok {
			assert.Contains(tt, err.Error(), "unexpected char")
		}
	})
}

func TestExamples(t *testing.T) {
	assert.NotEmpty(t, ExamplesList)
	for _, example := range ExamplesList {
		t.Run(example.Name, func(tt *testing.T) {
			assert.NotEmpty(tt, strings.TrimSpace(example.Source))
			output, err := Run(example.Source)
			assert.Nil(tt, err)
			assert.NotEmpty(tt, output)
		})
	}
}
