package cognition

import (
	"context"
	"testing"
)

func TestNullThinker(t *testing.T) {
	t.Run("think", func(t *testing.T) {
		thinker := NewNullThinker()
		result, err := thinker.Think(context.Background(), ThinkingRequest{
			Purpose: "test",
			Context: "test context",
		})
		if err != nil {
			t.Fatalf("Think: %v", err)
		}
		if result.Decision == "" {
			t.Error("expected non-empty decision")
		}
	})

	t.Run("thinkWithSchema", func(t *testing.T) {
		thinker := NewNullThinker()
		result, err := thinker.ThinkWithSchema(context.Background(), ThinkingRequest{
			Purpose: "test",
			Context: "test context",
		}, nil)
		if err != nil {
			t.Fatalf("ThinkWithSchema: %v", err)
		}
		if result.Decision == "" {
			t.Error("expected non-empty decision")
		}
	})
}
