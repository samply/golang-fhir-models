// Copyright 2019 - 2022 The Samply Community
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

package fhir

import (
	"encoding/json"
	"testing"
)

func TestObservationQuantityComparatorRoundTrip(t *testing.T) {
	for _, want := range []QuantityComparator{
		QuantityComparatorLessThan, QuantityComparatorLessOrEquals,
		QuantityComparatorGreaterOrEquals, QuantityComparatorGreaterThan,
	} {
		observation := Observation{
			Status:        ObservationStatusPreliminary,
			ValueQuantity: &Quantity{Comparator: &want},
		}
		data, err := json.Marshal(observation)
		if err != nil {
			t.Fatal(err)
		}
		got, err := UnmarshalObservation(data)
		if err != nil {
			t.Errorf("unmarshal comparator %q: %v", want, err)
			continue
		}
		if got.ValueQuantity == nil || got.ValueQuantity.Comparator == nil || *got.ValueQuantity.Comparator != want {
			t.Errorf("comparator %q did not survive round trip", want)
		}
	}
}
