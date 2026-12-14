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
	"context"

	"github.com/wso2/agent-manager/agent-manager-service/middleware/jwtassertion"
)

// callerSubject returns the acting user's token subject for created_by
// attribution, falling back to a marker when there is no user behind the call
// (a system client) rather than to a literal that would misattribute the change.
//
// Every handler that creates a resource records its creator through this
// function: the column is written once, at create time, and every listing and
// every GET shows that value from then on.
func callerSubject(ctx context.Context) string {
	if sub := jwtassertion.CallerSubject(ctx); sub != "" {
		return sub
	}
	return "system"
}
