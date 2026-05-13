package secs

import (
	"regexp"
	"testing"
)

func TestCreateUniqueIDFunctionScript(t *testing.T) {
	script := `function main(params) {
  const prefix = params.prefix || "";
  const timestamp = GoUtils.formatDate(Date.now(), "YYYYMMDDHHmmss");
  return prefix + timestamp;
}`

	got, _, err := RunFunctionScript("", nil, script, map[string]string{"prefix": "LOT_"})
	if err != nil {
		t.Fatalf("RunFunctionScript returned error: %v", err)
	}

	if ok, _ := regexp.MatchString(`^LOT_\d{14}$`, got); !ok {
		t.Fatalf("CreateUniqueID result = %q, want LOT_ followed by YYYYMMDDHHmmss", got)
	}
}

func TestFunctionScriptGlobalParamsCompatibility(t *testing.T) {
	script := `function main() {
  return params.prefix + "OK";
}`

	got, _, err := RunFunctionScript("", nil, script, map[string]string{"prefix": "LOT_"})
	if err != nil {
		t.Fatalf("RunFunctionScript returned error: %v", err)
	}

	if got != "LOT_OK" {
		t.Fatalf("RunFunctionScript result = %q, want LOT_OK", got)
	}
}
