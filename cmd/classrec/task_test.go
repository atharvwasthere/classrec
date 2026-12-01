package main

import (
	"encoding/xml"
	"testing"
)

// Promise: the task this version registers is read back as having its watchdog trigger, so the
// agent registers it again only when an older version registered it.
func TestRegisteredTaskHasTheWatchdog(t *testing.T) {
	var task registeredTask
	if err := xml.Unmarshal(utf8XML([]byte(taskXML(`C:\classrec\classrec.exe`, `PC\me`))), &task); err != nil {
		t.Fatal(err)
	}
	if task.Watchdog != watchdogEvery || task.UserID != `PC\me` {
		t.Errorf("read back %+v", task)
	}
}
