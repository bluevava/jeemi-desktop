package application

import "jeemi/internal/runtimeconfig"

func (s *Service) RuntimePreferences() (runtimeconfig.Preferences, error) {
	document, err := s.settingsStore.Load()
	if err != nil {
		return runtimeconfig.Preferences{}, err
	}
	return document.Runtime, nil
}

func (s *Service) DefaultLANBypassRules() []string {
	return runtimeconfig.DefaultLANBypassRules()
}

// RestoreRuntimeDefaults is an explicit Home action. Existing v1 settings
// retain their original defaults until the user confirms this reset.
func (s *Service) RestoreRuntimeDefaults() (runtimeconfig.Preferences, error) {
	return s.SaveRuntimePreferences(runtimeconfig.DefaultPreferences())
}

func (s *Service) ValidateRuntimeYAMLFragment(input runtimeconfig.YAMLFragmentInput) runtimeconfig.YAMLFragmentValidation {
	return runtimeconfig.ValidateYAMLFragment(input)
}

func (s *Service) SaveRuntimePreferences(input runtimeconfig.Preferences) (runtimeconfig.Preferences, error) {
	s.reconcileMu.Lock()
	defer s.reconcileMu.Unlock()
	if err := runtimeconfig.Validate(input); err != nil {
		_ = s.failRuntimeConfiguration(reconcileTriggerRuntimePreferences, "preferences", "runtime_preferences_invalid", err, nil)
		return runtimeconfig.Preferences{}, err
	}
	previous, err := s.RuntimePreferences()
	if err != nil {
		return runtimeconfig.Preferences{}, err
	}
	_, err = s.settingsStore.SetRuntimePreferences(input)
	if err != nil {
		return runtimeconfig.Preferences{}, err
	}
	// Persisted preferences are the desired state. Activation failures are
	// reported through RuntimeStatus.Configuration while the previous healthy
	// generation remains active; they do not roll back the user's saved intent.
	_ = s.reconcileSelectedWithTimeoutLocked(reconcileTriggerRuntimePreferences, &previous, reconcileAutomatic)
	return s.RuntimePreferences()
}
