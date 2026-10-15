package domain

import (
	"fmt"
	"strings"
)

type Locale string

const (
	LocaleSpanish Locale = "es"
	LocaleEnglish Locale = "en"
)

type Severity string

const (
	SeverityError   Severity = "error"
	SeverityWarning Severity = "warning"
)

type ValidationIssue struct {
	Field    string   `json:"field"`
	Code     string   `json:"code"`
	Severity Severity `json:"severity"`
}

type LanguagePreference struct {
	Interface Locale `json:"interface"`
	Response  Locale `json:"response"`
}

func DefaultLanguagePreference() LanguagePreference {
	return LanguagePreference{Interface: LocaleSpanish, Response: LocaleSpanish}
}

type Fact struct {
	Statement string `json:"statement"`
	Source    string `json:"source"`
}

type Constraint struct {
	Description string `json:"description"`
}

type Authority struct {
	ConcessionLimits []string `json:"concessionLimits"`
}

type NegotiationInput struct {
	Objective   string             `json:"objective"`
	Facts       []Fact             `json:"facts"`
	Constraints []Constraint       `json:"constraints"`
	Authority   *Authority         `json:"authority,omitempty"`
	Language    LanguagePreference `json:"language"`
}

func (input NegotiationInput) Validate() []ValidationIssue {
	var issues []ValidationIssue
	if strings.TrimSpace(input.Objective) == "" {
		issues = append(issues, ValidationIssue{Field: "objective", Code: "required", Severity: SeverityError})
	}
	if len(input.Facts) == 0 {
		issues = append(issues, ValidationIssue{Field: "facts", Code: "missing_context", Severity: SeverityWarning})
	} else {
		for i, fact := range input.Facts {
			if strings.TrimSpace(fact.Statement) == "" {
				issues = append(issues, ValidationIssue{Field: fmt.Sprintf("facts[%d].statement", i), Code: "required", Severity: SeverityError})
			}
			if strings.TrimSpace(fact.Source) == "" {
				issues = append(issues, ValidationIssue{Field: fmt.Sprintf("facts[%d].source", i), Code: "required", Severity: SeverityError})
			}
		}
	}
	for i, constraint := range input.Constraints {
		if strings.TrimSpace(constraint.Description) == "" {
			issues = append(issues, ValidationIssue{Field: fmt.Sprintf("constraints[%d].description", i), Code: "required", Severity: SeverityError})
		}
	}
	if !input.CanSuggestConcessions() {
		issues = append(issues, ValidationIssue{Field: "authority", Code: "authority_missing", Severity: SeverityWarning})
	}
	if !supportedLocale(input.Language.Interface) {
		issues = append(issues, ValidationIssue{Field: "language.interface", Code: "unsupported_locale", Severity: SeverityError})
	}
	if !supportedLocale(input.Language.Response) {
		issues = append(issues, ValidationIssue{Field: "language.response", Code: "unsupported_locale", Severity: SeverityError})
	}
	return issues
}

func (input NegotiationInput) CanSuggestConcessions() bool {
	if input.Authority == nil {
		return false
	}
	for _, limit := range input.Authority.ConcessionLimits {
		if strings.TrimSpace(limit) != "" {
			return true
		}
	}
	return false
}

func supportedLocale(locale Locale) bool {
	return locale == LocaleSpanish || locale == LocaleEnglish
}

type Position struct {
	Statement string `json:"statement"`
	Rationale string `json:"rationale"`
}

type Priority struct {
	Name      string `json:"name"`
	Rationale string `json:"rationale"`
}

type Scenario struct {
	Name        string   `json:"name"`
	Description string   `json:"description"`
	Assumptions []string `json:"assumptions"`
}

type Question struct {
	Question string `json:"question"`
	Purpose  string `json:"purpose"`
}

type Evidence struct {
	Claim         string `json:"claim"`
	FactStatement string `json:"factStatement"`
	Source        string `json:"source"`
}

type Concession struct {
	Proposal       string `json:"proposal"`
	AuthorityLimit string `json:"authorityLimit"`
}

type Brief struct {
	Positions        []Position   `json:"positions"`
	Priorities       []Priority   `json:"priorities"`
	Scenarios        []Scenario   `json:"scenarios"`
	Questions        []Question   `json:"questions"`
	ConcessionMatrix []Concession `json:"concessionMatrix"`
	Evidence         []Evidence   `json:"evidence"`
	Assumptions      []string     `json:"assumptions"`
}

func (brief Brief) ValidateAgainst(input NegotiationInput) []ValidationIssue {
	var issues []ValidationIssue
	for i, evidence := range brief.Evidence {
		field := fmt.Sprintf("evidence[%d]", i)
		if strings.TrimSpace(evidence.Claim) == "" {
			issues = append(issues, ValidationIssue{Field: field + ".claim", Code: "required", Severity: SeverityError})
		}
		if !input.containsFact(evidence.FactStatement, evidence.Source) {
			issues = append(issues, ValidationIssue{Field: field, Code: "unsupported_evidence", Severity: SeverityError})
		}
	}
	for i, concession := range brief.ConcessionMatrix {
		field := fmt.Sprintf("concessionMatrix[%d]", i)
		if strings.TrimSpace(concession.Proposal) == "" {
			issues = append(issues, ValidationIssue{Field: field + ".proposal", Code: "required", Severity: SeverityError})
		}
		if !input.CanSuggestConcessions() {
			issues = append(issues, ValidationIssue{Field: field, Code: "authority_required", Severity: SeverityError})
			continue
		}
		if !input.hasAuthorityLimit(concession.AuthorityLimit) {
			issues = append(issues, ValidationIssue{Field: field + ".authorityLimit", Code: "unsupported_limit", Severity: SeverityError})
		}
	}
	return issues
}

func (input NegotiationInput) containsFact(statement, source string) bool {
	statement = strings.TrimSpace(statement)
	source = strings.TrimSpace(source)
	if statement == "" || source == "" {
		return false
	}
	for _, fact := range input.Facts {
		if strings.TrimSpace(fact.Statement) == statement && strings.TrimSpace(fact.Source) == source {
			return true
		}
	}
	return false
}

func (input NegotiationInput) hasAuthorityLimit(limit string) bool {
	if input.Authority == nil {
		return false
	}
	limit = strings.TrimSpace(limit)
	if limit == "" {
		return false
	}
	for _, authorized := range input.Authority.ConcessionLimits {
		if strings.TrimSpace(authorized) == limit {
			return true
		}
	}
	return false
}

type MessageRole string

const (
	RoleUser      MessageRole = "user"
	RoleAssistant MessageRole = "assistant"
)

type Message struct {
	Role    MessageRole `json:"role"`
	Content string      `json:"content"`
	Locale  Locale      `json:"locale"`
}

type Conversation struct {
	ID       string           `json:"id"`
	Input    NegotiationInput `json:"input"`
	Brief    Brief            `json:"brief"`
	Messages []Message        `json:"messages"`
}
