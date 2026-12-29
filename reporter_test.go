package main

import (
	"errors"
	"slices"
	"strings"
	"testing"
	"testing/synctest"
	"time"
)

func TestRPMReporter(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		reporter := newRPMReporter()
		go reporter.Analyze()
		synctest.Wait()

		reporter.Successes() <- true
		reporter.Successes() <- true
		time.Sleep(30 * time.Second) // The synctest clock advances without a real wait.

		if got := reporter.Report(); got != "4" {
			t.Errorf("got %q, want 4 requests per minute", got)
		}
	})
}

func TestErrorReporter(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		reporter := newErrorReporter()
		go reporter.Analyze()
		synctest.Wait()

		for _, message := range []string{"timeout", "refused", "timeout"} {
			reporter.Errors() <- errors.New(message)
		}

		got := strings.Split(reporter.Report(), "\n")
		slices.Sort(got)
		want := []string{"refused\t(1 times)", "timeout\t(2 times)"}
		if !slices.Equal(got, want) {
			t.Errorf("got %q, want %q", got, want)
		}
	})
}

func TestErrorReporterWithoutErrors(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		reporter := newErrorReporter()
		go reporter.Analyze()
		synctest.Wait()

		if got := reporter.Report(); got != "" {
			t.Errorf("expected an empty report, got %q", got)
		}
	})
}
