// Copyright 2019 The Samply Development Community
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

// CareFrequency selects Timing.repeat.periodUnit for ServiceRequest.occurrenceTiming.
type CareFrequency int

const (
	CareFrequencyNone CareFrequency = iota
	CareFrequencyDaily
	CareFrequencyWeekly
)

// VisitTime selects Timing.repeat.when (event timing codes).
type VisitTime int

const (
	VisitTimeMorning     VisitTime = 1
	VisitTimeNoon        VisitTime = 2
	VisitTimeAfternoon   VisitTime = 3
	VisitTimeEvening     VisitTime = 4
)

// BuildServiceRequestOccurrenceTiming maps intake values to FHIR Timing for ServiceRequest.occurrenceTiming.
//
// requestedAdmissionDate is stored as Timing.event[0] (ISO-8601 date or dateTime).
// When careFrequency is Daily or Weekly, repeat uses frequency 1, period 1, and periodUnit d or wk.
// visitTime 1–4 sets when to MORN, NOON, AFT, or EVE.
// timingCode 5 sets code.text to "No preference was given"; 6 sets "Other" or timingCodeOtherText when non-empty.
// Returns nil if nothing would be populated.
func BuildServiceRequestOccurrenceTiming(
	requestedAdmissionDate string,
	careFrequency CareFrequency,
	visitTime VisitTime,
	timingCode int,
	timingCodeOtherText *string,
) *Timing {
	t := &Timing{}
	if requestedAdmissionDate != "" {
		t.Event = []string{requestedAdmissionDate}
	}
	if careFrequency == CareFrequencyDaily || careFrequency == CareFrequencyWeekly {
		unit := "d"
		if careFrequency == CareFrequencyWeekly {
			unit = "wk"
		}
		freq := 1
		period := "1"
		repeat := &TimingRepeat{
			Frequency:  &freq,
			Period:     &period,
			PeriodUnit: &unit,
		}
		switch visitTime {
		case VisitTimeMorning:
			repeat.When = []string{"MORN"}
		case VisitTimeNoon:
			repeat.When = []string{"NOON"}
		case VisitTimeAfternoon:
			repeat.When = []string{"AFT"}
		case VisitTimeEvening:
			repeat.When = []string{"EVE"}
		}
		t.Repeat = repeat
	}
	switch timingCode {
	case 5:
		s := "No preference was given"
		t.Code = &CodeableConcept{Text: &s}
	case 6:
		txt := "Other"
		if timingCodeOtherText != nil && *timingCodeOtherText != "" {
			txt = *timingCodeOtherText
		}
		t.Code = &CodeableConcept{Text: &txt}
	}
	if len(t.Event) == 0 && t.Repeat == nil && t.Code == nil {
		return nil
	}
	return t
}
