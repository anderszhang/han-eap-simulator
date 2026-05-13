package secs

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/dop251/goja"

	"github.com/arloliu/go-secs/secs2"
	"github.com/arloliu/go-secs/sml"
)

func jsTemplateToGo(template string) string {
	replacements := []struct{ from, to string }{
		{"YYYY", "2006"}, {"yyyy", "2006"},
		{"YY", "06"}, {"yy", "06"},
		{"MM", "01"},
		{"DD", "02"}, {"dd", "02"},
		{"HH", "15"},
		{"hh", "03"},
		{"mm", "04"},
		{"ss", "05"},
	}
	for _, r := range replacements {
		template = strings.ReplaceAll(template, r.from, r.to)
	}
	return template
}

func RunFunctionScript(lastRecv string, vars map[string]string, script string, params map[string]string) (string, []string, error) {
	vm := goja.New()

	varsMap := vm.NewObject()
	for k, v := range vars {
		varsMap.Set(k, v)
	}
	vm.Set("vars", varsMap)

	if len(params) > 0 {
		paramsMap := vm.NewObject()
		for k, v := range params {
			paramsMap.Set(k, v)
		}
		vm.Set("params", paramsMap)
	} else {
		vm.Set("params", vm.NewObject())
	}

	logEntries := make([]string, 0)

	vm.Set("GoUtils", map[string]any{
		"parseLastRecv": func(call goja.FunctionCall) goja.Value {
			if len(call.Arguments) < 1 {
				return goja.Undefined()
			}
			path, ok := call.Arguments[0].Export().(string)
			if !ok {
				return goja.Undefined()
			}
			node := GetNodeByPath(lastRecv, path)
			if node == nil {
				return goja.Null()
			}
			return vm.ToValue(node)
		},
		"getContext": func(call goja.FunctionCall) goja.Value {
			info := map[string]any{
				"sxFy":    "",
				"summary": "",
				"raw":     lastRecv,
				"node":    nil,
			}
			if lastRecv != "" {
				msgs, errs := sml.ParseHSMSSlow(lastRecv)
				if len(errs) == 0 && len(msgs) > 0 {
					msg := msgs[0]
					info["sxFy"] = fmt.Sprintf("S%dF%d", msg.StreamCode(), msg.FunctionCode())
					summary := lastRecv
					if len(summary) > 200 {
						summary = summary[:200] + "..."
					}
					info["summary"] = summary
					info["node"] = GetNodeByPath(lastRecv, "")
				}
			}
			return vm.ToValue(info)
		},
		"log": func(call goja.FunctionCall) goja.Value {
			parts := make([]string, len(call.Arguments))
			for i, arg := range call.Arguments {
				parts[i] = fmt.Sprintf("%v", arg.Export())
			}
			msg := strings.Join(parts, " ")
			logEntries = append(logEntries, msg)
			return goja.Undefined()
		},
		"formatDate": func(call goja.FunctionCall) goja.Value {
			if len(call.Arguments) < 2 {
				return goja.Undefined()
			}
			var t time.Time
			arg0 := call.Arguments[0].Export()
			switch v := arg0.(type) {
			case int64:
				t = time.Unix(v/1000, (v%1000)*1000000)
			case float64:
				ms := int64(v)
				t = time.Unix(ms/1000, (ms%1000)*1000000)
			case string:
				var err error
				for _, layout := range []string{time.RFC3339, "2006-01-02", "2006-01-02 15:04:05", "2006/01/02", "2006/01/02 15:04:05"} {
					t, err = time.Parse(layout, v)
					if err == nil {
						break
					}
				}
				if err != nil {
					return goja.Undefined()
				}
			default:
				return goja.Undefined()
			}
			template, ok := call.Arguments[1].Export().(string)
			if !ok {
				return goja.Undefined()
			}
			return vm.ToValue(t.Format(jsTemplateToGo(template)))
		},
	})

	_, err := vm.RunString(script)
	if err != nil {
		return "", logEntries, fmt.Errorf("script error: %v", err)
	}

	mainVal := vm.Get("main")
	if mainVal == nil {
		return "", logEntries, fmt.Errorf("main function not defined")
	}

	value, err := vm.RunString("main(params)")
	if err != nil {
		return "", logEntries, fmt.Errorf("main() error: %v", err)
	}

	switch v := value.Export().(type) {
	case string:
		return v, logEntries, nil
	default:
		return fmt.Sprintf("%v", v), logEntries, nil
	}
}

func GetNodeByPath(lastRecv string, indexPath string) map[string]any {
	if lastRecv == "" {
		return nil
	}
	msgs, errs := sml.ParseHSMSSlow(lastRecv)
	if len(errs) > 0 || len(msgs) == 0 {
		return nil
	}
	msg := msgs[0]
	root := msg.Item()

	indices := strings.Split(indexPath, ",")
	indexPathInts := make([]int, 0, len(indices))
	for _, idx := range indices {
		idx = strings.TrimSpace(idx)
		if idx == "" {
			continue
		}
		n, err := strconv.Atoi(idx)
		if err != nil {
			return nil
		}
		indexPathInts = append(indexPathInts, n)
	}

	var target secs2.Item
	if len(indexPathInts) == 0 {
		target = root
	} else {
		var err error
		target, err = root.Get(indexPathInts...)
		if err != nil {
			return nil
		}
	}

	return itemToMap(target)
}
