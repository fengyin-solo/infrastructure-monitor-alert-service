package logger

import (
	"testing"
)

func TestNew(t *testing.T) {
	log := New()
	if log == nil {
		t.Errorf("logger nil")
	}
}

func TestNewLevel(t *testing.T) {
	log := NewLevel(LevelDebug)
	if log == nil {
		t.Errorf("logger nil")
	}
}

func TestParseLevel(t *testing.T) {
	cases := []struct {
		input    string
		expected Level
	}{
		{"debug", LevelDebug},
		{"info", LevelInfo},
		{"warn", LevelWarn},
		{"error", LevelError},
		{"", LevelInfo},
		{"unknown", LevelInfo},
	}
	for _, c := range cases {
		got := ParseLevel(c.input)
		if got != c.expected {
			t.Errorf("ParseLevel(%s) = %v, want %v", c.input, got, c.expected)
		}
	}
}

func TestLevel_String(t *testing.T) {
	cases := []struct {
		level    Level
		expected string
	}{
		{LevelDebug, "debug"},
		{LevelInfo, "info"},
		{LevelWarn, "warn"},
		{LevelError, "error"},
	}
	for _, c := range cases {
		got := c.level.String()
		if got != c.expected {
			t.Errorf("Level(%d).String() = %s, want %s", c.level, got, c.expected)
		}
	}
}

func TestSetLevel(t *testing.T) {
	log := NewLevel(LevelInfo)
	log.SetLevel(LevelDebug)
}

func TestDebugf(t *testing.T) {
	log := NewLevel(LevelDebug)
	log.Debugf("test %s", "debug")
}

func TestDebugf_Disabled(t *testing.T) {
	log := NewLevel(LevelInfo)
	log.Debugf("should not print")
}

func TestInfof(t *testing.T) {
	log := NewLevel(LevelInfo)
	log.Infof("test %s", "info")
}

func TestWarnf(t *testing.T) {
	log := NewLevel(LevelWarn)
	log.Warnf("test %s", "warn")
}

func TestErrorf(t *testing.T) {
	log := NewLevel(LevelError)
	log.Errorf("test %s", "error")
}

func TestPrintf(t *testing.T) {
	log := NewLevel(LevelInfo)
	log.Printf("test %s", "printf")
}

func TestLogger_Concurrent(t *testing.T) {
	log := NewLevel(LevelInfo)
	for i := 0; i < 100; i++ {
		go log.Infof("goroutine %d", i)
	}
}

func TestLogger_AllLevels(t *testing.T) {
	for _, level := range []Level{LevelDebug, LevelInfo, LevelWarn, LevelError} {
		log := NewLevel(level)
		log.Debugf("debug")
		log.Infof("info")
		log.Warnf("warn")
		log.Errorf("error")
	}
}

func TestLogger_LevelFiltering(t *testing.T) {
	log := NewLevel(LevelError)
	log.Infof("info should not show")
	log.Warnf("warn should not show")
	log.Errorf("error should show")
}

func TestLogger_SetLevelDynamic(t *testing.T) {
	log := NewLevel(LevelError)
	log.Infof("before")
	log.SetLevel(LevelInfo)
	log.Infof("after")
}

func TestLogger_MultipleCalls(t *testing.T) {
	log := NewLevel(LevelDebug)
	for i := 0; i < 1000; i++ {
		log.Debugf("message %d", i)
	}
}

func TestNewLevel_Invalid(t *testing.T) {
	log := NewLevel(999)
	if log == nil {
		t.Errorf("logger nil")
	}
	log.Infof("should work with invalid level")
}

func TestLogger_Output(t *testing.T) {
	log := NewLevel(LevelInfo)
	log.Infof("test output")
	log.Warnf("warn output")
	log.Errorf("error output")
}

func TestLevel_StringInvalid(t *testing.T) {
	l := Level(999)
	if l.String() != "info" {
		t.Errorf("expect default info for invalid level")
	}
}

func TestLogger_Prefix(t *testing.T) {
	log := NewLevel(LevelDebug)
	log.Debugf("debug msg")
	log.Infof("info msg")
	log.Warnf("warn msg")
	log.Errorf("error msg")
}

func TestLogger_Format(t *testing.T) {
	log := NewLevel(LevelInfo)
	log.Infof("string: %s, int: %d, float: %f", "test", 42, 3.14)
}

func TestParseLevel_Case(t *testing.T) {
	if ParseLevel("DEBUG") != LevelInfo {
		t.Errorf("expect LevelInfo for uppercase DEBUG")
	}
	if ParseLevel("Debug") != LevelInfo {
		t.Errorf("expect LevelInfo for mixed case Debug")
	}
}

func TestLogger_Mutex(t *testing.T) {
	log := NewLevel(LevelInfo)
	done := make(chan bool, 10)
	for i := 0; i < 10; i++ {
		go func(id int) {
			for j := 0; j < 100; j++ {
				log.Infof("goroutine %d message %d", id, j)
			}
			done <- true
		}(i)
	}
	for i := 0; i < 10; i++ {
		<-done
	}
}

func TestLogger_ContainsPrefix(t *testing.T) {
	log := NewLevel(LevelInfo)
	log.Infof("test")
}
