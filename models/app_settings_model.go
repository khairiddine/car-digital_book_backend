package models

// APPSettings defines app-level settings such as privacy policy, terms, and version info
type APPSettings struct {
	PrivacyPolicy     string `bson:"privacy_policy" json:"privacyPolicy"`
	TermsConditions   string `bson:"terms_conditions" json:"termsConditions"`
	AppVersion        string `bson:"app_version" json:"appVersion"`
	MinimumAppVersion string `bson:"minimum_app_version" json:"minimumAppVersion"`
	CurrentAppVersion string `bson:"current_app_version" json:"currentAppVersion"`
}
