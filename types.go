package zillowpremieragent

// Auth carries the credentials needed to talk to www.zillow.com.
// Programmatic email/password login is not supported (PerimeterX
// blocks it); use CookieHeader.
type Auth struct {
	Email        string
	Password     string
	CookieHeader string

	// UserAgent must match the User-Agent of the browser session the
	// CookieHeader was captured from. PerimeterX fingerprints UA +
	// cookie together. If empty, the client uses a recent Safari UA
	// (the default UA Margie's session was captured with).
	UserAgent string
}

// User is the typed response from
// /rental-manager/proxy/rental-manager-api/api/v1/users/get. Fields
// are a curated subset of what the API ships — the most useful flags
// are surfaced as typed bools; the rest are flattened into Permissions.
type User struct {
	LoggedIn                       bool   `json:"loggedIn"`
	UserToken                      string `json:"userToken"`
	Email                          string `json:"email"`
	IsEmailVerified                bool   `json:"isEmailVerified"`
	IsIdVerified                   bool   `json:"isIdVerified"`
	IsUserBlocked                  bool   `json:"isUserBlocked"`
	PaymentsAccessAllowed          bool   `json:"paymentsAccessAllowed"`
	ApplicationsEnabled            bool   `json:"applicationsEnabled"`
	IsAcceptingApplications        bool   `json:"isAcceptingApplications"`
	IsMultifamilyCustomer          bool   `json:"isMultifamilyCustomer"`
	IsRocketshipCustomer           bool   `json:"isRocketshipCustomer"`
	IsLeasingBeta                  bool   `json:"isLeasingBeta"`
	IsPostingPathAdmin             bool   `json:"isPostingPathAdmin"`
	IsImpersonationAllowed         bool   `json:"isImpersonationAllowed"`
	HasAcceptedZillowRentalTerms   bool   `json:"hasAcceptedZillowRentalUserTerms"`
	IsHousingConnector             bool   `json:"isHousingConnector"`
	IsPropertyManagerCompanyAdmin  bool   `json:"isPropertyManagerCompanyAdmin"`
	IsSelfServeCustomer            bool   `json:"isSelfServeCustomer"`
	CanAccessAnalytics             bool   `json:"canAccessAnalytics"`
	CanAccessMainAnalytics         bool   `json:"canAccessMainAnalytics"`
	CanAccessContacts              bool   `json:"canAccessContacts"`
	CanAccessMainContacts          bool   `json:"canAccessMainContacts"`
	CanAccessMultiFamilyResources  bool   `json:"canAccessMultiFamilyResources"`
	CanAccessBilling               bool   `json:"canAccessBilling"`
	CanAccessUserManagement        bool   `json:"canAccessUserManagement"`
	CanAddListing                  bool   `json:"canAddListing"`
	CanUpdateListing               bool   `json:"canUpdateListing"`
	CanRespondToReview             bool   `json:"canRespondToReview"`
}

// UsersGetResponse is the outer envelope around the User payload.
type UsersGetResponse struct {
	Response User `json:"response"`
}

// APIResult is what GetAPI returns for arbitrary JSON endpoints. If
// the body parses as JSON, Data is populated; otherwise Raw carries
// the bytes verbatim.
type APIResult struct {
	Path       string `json:"path"`
	StatusCode int    `json:"status_code"`
	Data       any    `json:"data,omitempty"`
	Raw        string `json:"raw,omitempty"`
}

// PageResult is the envelope returned by raw page fetches.
type PageResult struct {
	URL          string `json:"url"`
	StatusCode   int    `json:"status_code"`
	ContentBytes int    `json:"content_bytes"`
	Title        string `json:"title,omitempty"`
	HTML         string `json:"html,omitempty"`
}
