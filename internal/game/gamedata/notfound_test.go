// SPDX-License-Identifier: GPL-3.0-only

package gamedata

import (
	"errors"
	"net/url"
	"strings"
	"testing"

	"gotest.tools/v3/assert"
)

func TestMissingGameReportOmitsPrivatePath(t *testing.T) {
	t.Parallel()
	_, err := Resolve(t.TempDir())
	failure, ok := errors.AsType[*NotFound](err)
	assert.Assert(t, ok)

	draft, err := url.Parse(failure.IssueURL())
	assert.NilError(t, err)

	body := draft.Query().Get("body")
	assert.Assert(t, strings.Contains(body, "main/startup/data.000"))
	assert.Assert(t, !strings.Contains(body, t.Name()))
}
