package config_test

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"github.com/JoshuaPangaribuan/movieku/internal/pkg/config"
)

func TestSecretValueNeverLeaks(t *testing.T) {
	const plain = "hunter2"
	secret := config.NewSecretValue(plain)
	nested := struct{ hidden config.SecretValue }{secret}

	var outputs []string
	for _, verb := range []string{"%v", "%+v", "%#v", "%s", "%q", "%d", "%x"} {
		outputs = append(outputs, fmt.Sprintf(verb, secret), fmt.Sprintf(verb, nested))
	}
	encoded, err := json.Marshal(map[string]any{"dsn": secret})
	if err != nil {
		t.Fatal(err)
	}
	outputs = append(outputs, string(encoded))

	for _, out := range outputs {
		if strings.Contains(out, plain) || strings.Contains(out, fmt.Sprintf("%x", plain)) {
			t.Errorf("secret leaked in %q", out)
		}
	}
	if secret.Reveal() != plain {
		t.Errorf("Reveal() = %q, want %q", secret.Reveal(), plain)
	}
}
