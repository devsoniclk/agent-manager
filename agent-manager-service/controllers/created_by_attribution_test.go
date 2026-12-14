// Copyright (c) 2026, Choreo Labs LLC. (https://choreolabs.com).
//
// Choreo Labs licenses this file to you under the Apache License,
// Version 2.0 (the "License"); you may not use this file except
// in compliance with the License.
// You may obtain a copy of the License at
//
// http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing,
// software distributed under the License is distributed on an
// "AS IS" BASIS, WITHOUT WARRANTIES OR CONDITIONS OF ANY
// KIND, either express or implied.  See the License for the
// specific language governing permissions and limitations
// under the License.

package controllers

import (
	"bytes"
	"go/ast"
	"go/parser"
	"go/printer"
	"go/token"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// A created resource records its creator once, at create time, and every listing and every GET
// shows that value from then on. A literal there attributes a user's action to the platform for
// good, which is what #2695 reports for LLM providers, templates, LLM proxies and MCP proxies.
//
// The create handlers hold concrete services, so a test cannot stand in for one and read the
// argument it is given. The call sites are checked instead, which also covers a handler added
// later.
func TestCreateCallsRecordTheCallerAndNotALiteral(t *testing.T) {
	files, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatalf("list controllers: %v", err)
	}

	fset := token.NewFileSet()
	checked := 0

	for _, path := range files {
		if strings.HasSuffix(path, "_test.go") {
			continue
		}

		file, err := parser.ParseFile(fset, path, nil, 0)
		if err != nil {
			t.Fatalf("parse %s: %v", path, err)
		}

		ast.Inspect(file, func(node ast.Node) bool {
			call, ok := node.(*ast.CallExpr)
			if !ok {
				return true
			}

			selector, ok := call.Fun.(*ast.SelectorExpr)
			if !ok || (selector.Sel.Name != "Create" && selector.Sel.Name != "CreateAndDeploy") {
				return true
			}

			checked++

			for _, arg := range call.Args {
				literal, ok := arg.(*ast.BasicLit)
				if !ok || literal.Kind != token.STRING {
					continue
				}

				value, err := strconv.Unquote(literal.Value)
				if err != nil || value == "" {
					continue
				}

				var receiver bytes.Buffer
				if err := printer.Fprint(&receiver, fset, selector.X); err != nil {
					receiver.WriteString("?")
				}

				t.Errorf("%s: %s.%s is given the literal %q; the creator is callerSubject(ctx)",
					file.Name.Name, receiver.String(), selector.Sel.Name, value)
			}

			return true
		})
	}

	if checked == 0 {
		t.Fatal("no Create call found in this package, so this check no longer covers anything")
	}
}
