package entity

import (
	"fmt"
	"strings"

	"github.com/JoshuaPangaribuan/movieku/internal/modules/users/domain"
	"github.com/JoshuaPangaribuan/movieku/internal/pkg/apperror"
)

const (
	duplicateIdentifierMessage = 4000007
	passwordNode               = "password"
)

type RegistrationFlow struct {
	ID string `json:"id"`
	UI struct {
		Messages []Message `json:"messages"`
		Nodes    []struct {
			Attributes struct {
				Name string `json:"name"`
			} `json:"attributes"`
			Messages []Message `json:"messages"`
		} `json:"nodes"`
	} `json:"ui"`
}

type Message struct {
	ID   int64  `json:"id"`
	Text string `json:"text"`
}

type RegistrationSubmission struct {
	Method   string `json:"method"`
	Password string `json:"password"`
	Traits   Traits `json:"traits"`
}

type RegistrationResult struct {
	Identity Identity `json:"identity"`
}

func NewRegistrationSubmission(profile domain.Profile, password string) RegistrationSubmission {
	return RegistrationSubmission{Method: "password", Password: password, Traits: NewTraits(profile)}
}

func (f RegistrationFlow) Rejection() error {
	for _, message := range f.UI.Messages {
		if message.ID == duplicateIdentifierMessage {
			return domain.ErrEmailAlreadyRegistered
		}
	}

	var passwordProblems []apperror.FieldError
	var otherProblems []string
	for _, message := range f.UI.Messages {
		otherProblems = append(otherProblems, fmt.Sprintf("%d", message.ID))
	}
	for _, node := range f.UI.Nodes {
		for _, message := range node.Messages {
			if node.Attributes.Name == passwordNode {
				passwordProblems = append(passwordProblems, apperror.FieldError{Field: passwordNode, Message: message.Text})
			} else {
				otherProblems = append(otherProblems, fmt.Sprintf("%s %d", node.Attributes.Name, message.ID))
			}
		}
	}
	if len(otherProblems) == 0 && len(passwordProblems) > 0 {
		return domain.ErrPasswordRejected.WithFields(passwordProblems)
	}
	return fmt.Errorf("identity service rejected the registration: [%s]", strings.Join(otherProblems, ", "))
}
