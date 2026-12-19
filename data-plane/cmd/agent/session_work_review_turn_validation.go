package main

import (
	"strings"
)

// A turn owns one question and its drafts. An unrelated patch must still be
// able to update an older turn that predates the choice requirement.
func validateTurnQuestion(previous *workTurn, input *workTurnInput) error {
	question := input.Question
	if previous != nil && !input.named("question") {
		if !input.named("choices") {
			return nil
		}
		question = previous.Question
	}
	if question == nil {
		return nil
	}
	if strings.TrimSpace(*question) == "" || isFreeInputPlaceholder(*question) {
		return workFail("invalid_argument", "question must state the decision")
	}
	var choices []workChoice
	if input.rawChoices != nil {
		choices = *input.rawChoices
	} else if previous != nil && previous.Question != nil && *previous.Question == *question && !input.named("choices") {
		choices = previous.Choices
	}
	return validateQuestionOffers(choices)
}

func validateQuestionOffers(choices []workChoice) error {
	if len(choices) > workChoiceMax {
		return workFail("invalid_argument", "too many choices")
	}
	real := false
	for _, c := range choices {
		if strings.TrimSpace(c.Label) == "" || len(c.Label) > workChoiceLabelMax || strings.TrimSpace(c.RequestText) == "" || len(c.RequestText) > workChoiceTextMax {
			return workFail("invalid_argument", "each choice needs a bounded label and request_text")
		}
		if c.Action != "" && !containsString(workDecisions, c.Action) {
			return workFail("invalid_argument", "unrecognized choice action")
		}
		if !isFreeInputPlaceholder(c.Label) && !isFreeInputPlaceholder(c.RequestText) {
			real = true
		}
	}
	if !real {
		return workFail("invalid_argument", "a question must offer a request to send; free input is already available")
	}
	return nil
}
