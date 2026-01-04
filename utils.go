package groq

// Helper functions to create pointers for optional fields.
func String(v string) *string    { return &v }
func Int(v int) *int             { return &v }
func Float64(v float64) *float64 { return &v }
func Bool(v bool) *bool          { return &v }
