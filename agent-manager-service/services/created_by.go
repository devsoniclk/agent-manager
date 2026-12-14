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

package services

import (
	"context"

	"github.com/wso2/agent-manager/agent-manager-service/middleware/jwtassertion"
	"github.com/wso2/agent-manager/agent-manager-service/models"
)

// createdByFor returns the creator recorded for a resource a user creates: the token subject
// of the caller, or a marker when there is no user behind the call (a system client).
//
// The value is written once, at create time, and every listing and every GET shows it from
// then on, so a literal here attributes a user's action to the platform for good.
func createdByFor(ctx context.Context) string {
	if sub := jwtassertion.CallerSubject(ctx); sub != "" {
		return sub
	}
	return models.UserRoleSystem
}
