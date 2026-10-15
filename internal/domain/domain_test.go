package domain

import (
	"reflect"
	"testing"
)

func TestDefaultLanguagePreferenceUsesSpanish(t *testing.T) {
	got := DefaultLanguagePreference()
	want := LanguagePreference{Interface: LocaleSpanish, Response: LocaleSpanish}
	if got != want {
		t.Fatalf("DefaultLanguagePreference() = %#v, want %#v", got, want)
	}
}

func TestNegotiationInputValidationFindsMissingRequiredDataWithoutMutation(t *testing.T) {
	input := validInput()
	input.Objective = "  "
	input.Facts[0].Source = " "
	before := cloneInput(input)

	issues := input.Validate()
	if !hasIssue(issues, "objective", "required", SeverityError) {
		t.Errorf("Validate() issues = %#v, want required objective error", issues)
	}
	if !hasIssue(issues, "facts[0].source", "required", SeverityError) {
		t.Errorf("Validate() issues = %#v, want required fact source error", issues)
	}
	if !reflect.DeepEqual(input, before) {
		t.Errorf("Validate() mutated input: got %#v, before %#v", input, before)
	}
}

func TestNegotiationInputWarnsWhenFactsOrAuthorityAreMissing(t *testing.T) {
	input := NegotiationInput{
		Objective: "Prepare a renewal negotiation",
		Language:  DefaultLanguagePreference(),
	}

	issues := input.Validate()
	if !hasIssue(issues, "facts", "missing_context", SeverityWarning) {
		t.Errorf("Validate() issues = %#v, want missing facts warning", issues)
	}
	if !hasIssue(issues, "authority", "authority_missing", SeverityWarning) {
		t.Errorf("Validate() issues = %#v, want missing authority warning", issues)
	}
	for _, issue := range issues {
		if issue.Severity == SeverityError {
			t.Errorf("missing optional context must not block brief preparation, got %#v", issue)
		}
	}
	if input.CanSuggestConcessions() {
		t.Error("CanSuggestConcessions() = true without an authority limit, want false")
	}
}

func TestNegotiationInputRejectsUnsupportedLocales(t *testing.T) {
	for _, test := range []struct {
		name  string
		field string
		set   func(*LanguagePreference)
	}{
		{
			name:  "interface locale",
			field: "language.interface",
			set:   func(language *LanguagePreference) { language.Interface = Locale("fr") },
		},
		{
			name:  "response locale",
			field: "language.response",
			set:   func(language *LanguagePreference) { language.Response = Locale("fr") },
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			input := validInput()
			test.set(&input.Language)
			if issues := input.Validate(); !hasIssue(issues, test.field, "unsupported_locale", SeverityError) {
				t.Fatalf("Validate() issues = %#v, want unsupported locale for %s", issues, test.field)
			}
		})
	}
}

func TestBriefValidationRequiresSourceEvidenceAndAuthorizedConcessions(t *testing.T) {
	input := validInput()
	brief := Brief{
		Evidence: []Evidence{{
			Claim:         "The current agreement expires in June.",
			FactStatement: input.Facts[0].Statement,
			Source:        input.Facts[0].Source,
		}},
		ConcessionMatrix: []Concession{{
			Proposal:       "Offer one additional support review.",
			AuthorityLimit: "One additional support review",
		}},
	}
	if issues := brief.ValidateAgainst(input); len(issues) != 0 {
		t.Fatalf("ValidateAgainst(valid brief) = %#v, want no issues", issues)
	}

	unsupportedEvidence := brief
	unsupportedEvidence.Evidence = append([]Evidence(nil), brief.Evidence...)
	unsupportedEvidence.Evidence[0].FactStatement = "The customer has approved a price reduction."
	if issues := unsupportedEvidence.ValidateAgainst(input); !hasIssue(issues, "evidence[0]", "unsupported_evidence", SeverityError) {
		t.Errorf("ValidateAgainst() issues = %#v, want unsupported evidence error", issues)
	}

	unsupportedLimit := brief
	unsupportedLimit.ConcessionMatrix = append([]Concession(nil), brief.ConcessionMatrix...)
	unsupportedLimit.ConcessionMatrix[0].AuthorityLimit = "Ten percent discount"
	if issues := unsupportedLimit.ValidateAgainst(input); !hasIssue(issues, "concessionMatrix[0].authorityLimit", "unsupported_limit", SeverityError) {
		t.Errorf("ValidateAgainst() issues = %#v, want unsupported authority limit error", issues)
	}

	withoutAuthority := input
	withoutAuthority.Authority = nil
	if issues := brief.ValidateAgainst(withoutAuthority); !hasIssue(issues, "concessionMatrix[0]", "authority_required", SeverityError) {
		t.Errorf("ValidateAgainst() issues = %#v, want authority-required error", issues)
	}
}

func validInput() NegotiationInput {
	return NegotiationInput{
		Objective: "Prepare a service agreement renewal",
		Facts: []Fact{{
			Statement: "The agreement expires on June 30.",
			Source:    "Current agreement, section 4",
		}},
		Constraints: []Constraint{{Description: "Do not extend beyond one year."}},
		Authority:   &Authority{ConcessionLimits: []string{"One additional support review"}},
		Language:    LanguagePreference{Interface: LocaleSpanish, Response: LocaleEnglish},
	}
}

func cloneInput(input NegotiationInput) NegotiationInput {
	input.Facts = append([]Fact(nil), input.Facts...)
	input.Constraints = append([]Constraint(nil), input.Constraints...)
	if input.Authority != nil {
		authority := *input.Authority
		authority.ConcessionLimits = append([]string(nil), authority.ConcessionLimits...)
		input.Authority = &authority
	}
	return input
}

func hasIssue(issues []ValidationIssue, field, code string, severity Severity) bool {
	for _, issue := range issues {
		if issue.Field == field && issue.Code == code && issue.Severity == severity {
			return true
		}
	}
	return false
}
