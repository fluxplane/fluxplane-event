package event

// Sensitivity classifies how carefully an event record should be exposed.
type Sensitivity string

const (
	SensitivityPublic       Sensitivity = "public"
	SensitivityInternal     Sensitivity = "internal"
	SensitivityRestricted   Sensitivity = "restricted"
	SensitivityConfidential Sensitivity = "confidential"
	SensitivitySecret       Sensitivity = "secret"
)

// Sensitivities returns the stable sensitivity vocabulary.
func Sensitivities() []Sensitivity {
	return []Sensitivity{SensitivityPublic, SensitivityInternal, SensitivityRestricted, SensitivityConfidential, SensitivitySecret}
}

// NormalizeSensitivity returns a safe default for missing sensitivity.
func NormalizeSensitivity(sensitivity Sensitivity) Sensitivity {
	if sensitivity == "" {
		return SensitivityRestricted
	}
	return sensitivity
}
