// Copyright 2026 Alibaba Group Holding Ltd.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package controller

import (
	"fmt"
	"net/http"

	"github.com/alibaba/opensandbox/execd/pkg/web/model"
)

// maxFilesystemBatchItems bounds the number of paths / rename items accepted by
// a single filesystem batch request (mirrors `maxItems` in specs/execd-api.yaml).
const maxFilesystemBatchItems = 1000

// rejectOversizedBatch responds 400 and returns true when n exceeds the batch limit.
func (c *FilesystemController) rejectOversizedBatch(n int) bool {
	if n <= maxFilesystemBatchItems {
		return false
	}
	c.RespondError(
		http.StatusBadRequest,
		model.ErrorCodeInvalidRequest,
		fmt.Sprintf("too many items in request: %d (max %d)", n, maxFilesystemBatchItems),
	)
	return true
}
