// Copyright 2026 Blink Labs Software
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

package common_test

import (
	"encoding/hex"
	"strings"
	"testing"

	"github.com/blinklabs-io/gouroboros/ledger/common"
	"github.com/stretchr/testify/require"
)

// The constructor of a native script and the slot of a time lock are words in
// the reference ledger. An integer destination also reads a simple value, and
// an integer inside a tag, as that integer, so the decoder must refuse them
// itself.
func TestNativeScriptIntegerFieldsMustBeUnsignedIntegers(t *testing.T) {
	t.Parallel()
	keyHash := "581c" + strings.Repeat("00", 28)
	for _, tc := range []struct {
		name  string
		wire  string
		valid bool
	}{
		{"pubkey", "82" + "00" + keyHash, true},
		{"pubkey type as simple value", "82" + "e0" + keyHash, false},
		{"pubkey type as null", "82" + "f6" + keyHash, false},
		{"pubkey type in a tag", "82" + "d90100" + "00" + keyHash, false},
		{"all", "82" + "01" + "80", true},
		{"all type as simple value", "82" + "e1" + "80", false},
		{"all type in a tag", "82" + "d90100" + "01" + "80", false},
		{"n-of-k type as simple value", "83" + "e3" + "00" + "80", false},
		{"invalid before", "82" + "04" + "05", true},
		{"invalid before, slot 250", "82" + "04" + "18fa", true},
		{"invalid before type as simple value", "82" + "e4" + "05", false},
		{"invalid before slot as simple value", "82" + "04" + "e5", false},
		{"invalid before slot as null", "82" + "04" + "f6", false},
		{"invalid before slot as undefined", "82" + "04" + "f7", false},
		{"invalid before slot in a tag", "82" + "04" + "d90100" + "18fa", false},
		{"invalid before slot negative", "82" + "04" + "20", false},
		{"invalid before slot as byte string", "82" + "04" + "4105", false},
		{"invalid before slot missing", "82" + "04", false},
		{"invalid hereafter", "82" + "05" + "05", true},
		{"invalid hereafter slot as simple value", "82" + "05" + "e5", false},
		{"invalid hereafter slot in a tag", "82" + "05" + "c2" + "4105", false},
		{"indefinite invalid before", "9f" + "04" + "05" + "ff", true},
		{
			"indefinite invalid before slot as simple value",
			"9f" + "04" + "e5" + "ff",
			false,
		},
		{"nested slot as simple value", "82" + "01" + "81" + "8204e5", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			wire, err := hex.DecodeString(tc.wire)
			require.NoError(t, err)
			var script common.NativeScript
			err = script.UnmarshalCBOR(wire)
			if tc.valid {
				require.NoError(t, err)
				return
			}
			require.Error(t, err)
		})
	}
}
