package test

import (
	"io/ioutil"
	"os"
	"os/exec"
	"strings"
	"testing"
)

func TestValidOneOfUseCase(t *testing.T) {
	output, err := checkTypeScript(t, "valid.ts", `
import {LogEntryLevel, LogService} from "./log.pb";
import {DataSource} from "./datasource/datasource.pb"
import {Environment} from "./environment.pb"

(async () => {
  const cloudSourceResult = await LogService.FetchLog({
    source: DataSource.Cloud,
    service: "cloudService"
  })

  const dataCentreSourceResult = await LogService.StreamLog({
    source: DataSource.DataCentre,
    application: "data-centre-app"
  })

  const pushLogResult = await LogService.PushLog({
    entry: {
      service: "test",
      level: LogEntryLevel.INFO,
      elapsed: 5,
      env: Environment.Production,
      message: "error message ",
      tags: ["activity1", "service1"],
      timestamp: 1592221950509.390,
      hasStackTrace: true,
      stackTraces: [{
        exception: {
          type: 'network',
          message: "timeout connecting to xyz",
        },
        lines: [{
          identifier: "A.method1",
          file: "a.java",
          line: "233",
        }],
      }],
    },
    source: DataSource.Cloud
  })
})()
    `)
	if err != nil {
		t.Fatalf("valid oneof failed type checking: %v\n%s", err, output)
	}
}

func TestInvalidOneOfUseCase(t *testing.T) {
	output, err := checkTypeScript(t, "invalid.ts", `
import {LogService} from "./log.pb";
import {DataSource} from "./datasource/datasource.pb"

(async () => {
  const cloudSourceResult = await LogService.FetchLog({
    source: DataSource.Cloud,
    service: "cloudService",
    application: "cloudApplication"
  })

})()
    `)
	if err == nil || !strings.Contains(string(output), "invalid.ts(") || !strings.Contains(string(output), "error TS2345:") {
		t.Fatalf("expected oneof type error: %v\n%s", err, output)
	}
}

func checkTypeScript(t *testing.T, name, source string) ([]byte, error) {
	t.Helper()
	path := "../testdata/" + name
	if err := ioutil.WriteFile(path, []byte(source), 0644); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := os.Remove(path); err != nil {
			t.Error(err)
		}
	})
	cmd := exec.Command("node", "node_modules/typescript/bin/tsc", "--project", ".", "--noEmit", "--pretty", "false")
	cmd.Dir = "../testdata"
	return cmd.CombinedOutput()
}
