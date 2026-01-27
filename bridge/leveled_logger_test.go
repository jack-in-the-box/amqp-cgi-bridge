package bridge

import (
	"testing"
)

type testLogger struct {
	debugCalled bool
	infoCalled  bool
	errorCalled bool
}

func (t *testLogger) Debug(msg string, rec map[string]interface{}) {
	t.debugCalled = true
}

func (t *testLogger) Debugf(format string, args ...interface{}) {
	t.debugCalled = true
}

func (t *testLogger) Infof(format string, args ...interface{}) {
	t.infoCalled = true
}

func (t *testLogger) Error(msg string, rec map[string]interface{}) {
	t.errorCalled = true
}

func (t *testLogger) Errorf(format string, args ...interface{}) {
	t.errorCalled = true
}

func TestLeveledLogger_DebugLevel(t *testing.T) {
	inner := &testLogger{}
	l := NewLeveledLogger(inner, LevelDebug)

	l.Debug("test", nil)
	l.Debugf("test %s", "msg")
	l.Infof("test %s", "msg")
	l.Error("test", nil)
	l.Errorf("test %s", "msg")

	if !inner.debugCalled {
		t.Error("Debug should be called at LevelDebug")
	}
	if !inner.infoCalled {
		t.Error("Info should be called at LevelDebug")
	}
	if !inner.errorCalled {
		t.Error("Error should be called at LevelDebug")
	}
}

func TestLeveledLogger_InfoLevel(t *testing.T) {
	inner := &testLogger{}
	l := NewLeveledLogger(inner, LevelInfo)

	l.Debug("test", nil)
	l.Debugf("test %s", "msg")

	if inner.debugCalled {
		t.Error("Debug should NOT be called at LevelInfo")
	}

	l.Infof("test %s", "msg")
	l.Errorf("test %s", "msg")

	if !inner.infoCalled {
		t.Error("Info should be called at LevelInfo")
	}
	if !inner.errorCalled {
		t.Error("Error should be called at LevelInfo")
	}
}

func TestLeveledLogger_ErrorLevel(t *testing.T) {
	inner := &testLogger{}
	l := NewLeveledLogger(inner, LevelError)

	l.Debug("test", nil)
	l.Infof("test %s", "msg")

	if inner.debugCalled {
		t.Error("Debug should NOT be called at LevelError")
	}
	if inner.infoCalled {
		t.Error("Info should NOT be called at LevelError")
	}

	l.Errorf("test %s", "msg")

	if !inner.errorCalled {
		t.Error("Error should be called at LevelError")
	}
}

func TestParseLogLevel(t *testing.T) {
	tests := []struct {
		input    string
		expected LogLevel
	}{
		{"debug", LevelDebug},
		{"DEBUG", LevelDebug},
		{"info", LevelInfo},
		{"INFO", LevelInfo},
		{"error", LevelError},
		{"ERROR", LevelError},
		{"unknown", LevelInfo}, // default
		{"", LevelInfo},        // default
	}

	for _, test := range tests {
		result := ParseLogLevel(test.input)
		if result != test.expected {
			t.Errorf("ParseLogLevel(%q) = %v, want %v", test.input, result, test.expected)
		}
	}
}
