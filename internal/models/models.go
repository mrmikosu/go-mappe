package models

import "time"

const DefaultSectionsJSON = `[{"id":"header","enabled":true},{"id":"photo","enabled":true},{"id":"bio","enabled":true},{"id":"skills","enabled":true},{"id":"career","enabled":true},{"id":"references","enabled":true},{"id":"video","enabled":true},{"id":"documents","enabled":true},{"id":"contact","enabled":true}]`

type User struct {
	ID                    int64
	Email                 string
	PasswordHash          string
	DisplayName           string
	SessionVersion        int
	IsAdmin               bool
	EmailVerifiedAt       *time.Time
	OnboardingCompletedAt *time.Time
	CreatedAt             time.Time
}

type AppSettings struct {
	ID              string
	BaseURL         string
	UpdatedAt       time.Time
	UpdatedByUserID int64
}

type Profile struct {
	ID                  int64
	UserID              int64
	FirstName           string
	LastName            string
	Headline            string
	ClaimQuote          string
	ShortBio            string
	MiniBio             string
	Phone               string
	City                string
	Street              string
	PostalCode          string
	Country             string
	LinkedInURL         string
	WebsiteURL          string
	SkillsJSON          string
	PhotoPath           string
	VideoPath           string
	VideoMime           string
	QRStyleJSON         string
	QRLogoPath          string
	PublishTemplate     string
	PublishVideoCRT     bool
	PublishSectionsJSON string
	UpdatedAt           time.Time
}

func (p Profile) FullName() string {
	return p.FirstName + " " + p.LastName
}

type CareerEntry struct {
	ID              int64  `json:"id"`
	ProfileID       int64  `json:"profile_id"`
	Kind            string `json:"kind"`
	Title           string `json:"title"`
	Org             string `json:"org"`
	StartDate       string `json:"start_date"`
	EndDate         string `json:"end_date"`
	Description     string `json:"description"`
	Featured        bool   `json:"featured"`
	IsHighestDegree bool   `json:"is_highest_degree"`
	SortOrder       int    `json:"sort_order"`
}

type Reference struct {
	ID        int64  `json:"id"`
	ProfileID int64  `json:"profile_id"`
	Name      string `json:"name"`
	Role      string `json:"role"`
	URL       string `json:"url"`
	LogoPath  string `json:"logo_path"`
	SortOrder int    `json:"sort_order"`
}

type Document struct {
	ID        int64
	ProfileID int64
	Title     string
	FilePath  string
	MimeType  string
	SizeBytes int64
	SortOrder int
}

type Publication struct {
	ID           int64
	ProfileID    int64
	TokenHash    string
	PublicToken  string
	Status       string
	SnapshotJSON string
	HTMLPath     string
	PublishedAt  time.Time
}

type ShortCard struct {
	ID            int64
	ProfileID     int64
	PublicationID int64
	Title         string
	ContentJSON   string
	PrintSize     string
	PrintLayout   string
	PrintMode     string
	TemplateID    string
	Quantity      int
	ShowPhoto     bool
	Status        string
	PDFPath       string
	GeneratedAt   *time.Time
	CreatedAt     time.Time
}

type QrCode struct {
	ID              int64
	ProfileID       int64
	PublicationID   int64
	ShortCardID     int64
	ShortCardTitle  string // joined from short_cards; empty if none
	TokenHash       string
	PublicToken     string
	CopyCode        string
	CopyIndex       int
	Label           string
	Status          string
	SVGPath         string
	RecipientName   string
	GivenAt         string
	Note            string
	CreatedAt       time.Time
	ScanCount       int
	SessionCount    int
	AvgDwellMs      int
	DocClicks       int
	EngagementScore int // scans*1 + sessions*2 + doc_clicks*3
	LastScanAt      *time.Time
}

// QrGroup is a series bucket for the QR management UI.
type QrGroup struct {
	Key   string // short_card id as string, or "none"
	ID    int64
	Title string
	Rows  []QrCode
}

type DeviceCounts struct {
	Mobile  int
	Tablet  int
	Desktop int
	Unknown int
}

type PublishSection struct {
	ID      string `json:"id"`
	Enabled bool   `json:"enabled"`
}

type RefSnap struct {
	ID      int64  `json:"id"`
	Name    string `json:"name"`
	Role    string `json:"role"`
	URL     string `json:"url"`
	HasLogo bool   `json:"has_logo"`
}

type DocSnap struct {
	ID    int64  `json:"id"`
	Title string `json:"title"`
}

// MappeSnapshot is stored as JSON on publish.
type MappeSnapshot struct {
	Template    string           `json:"template"`
	VideoCRT    bool             `json:"video_crt"`
	Sections    []PublishSection `json:"sections"`
	FirstName   string           `json:"first_name"`
	LastName    string           `json:"last_name"`
	Headline    string           `json:"headline"`
	ClaimQuote  string           `json:"claim_quote"`
	ShortBio    string           `json:"short_bio"`
	MiniBio     string           `json:"mini_bio"`
	Phone       string           `json:"phone"`
	City        string           `json:"city"`
	Street      string           `json:"street"`
	PostalCode  string           `json:"postal_code"`
	Country     string           `json:"country"`
	Email       string           `json:"email"`
	LinkedInURL string           `json:"linkedin_url"`
	WebsiteURL  string           `json:"website_url"`
	Skills      []string         `json:"skills"`
	HasPhoto    bool             `json:"has_photo"`
	HasVideo    bool             `json:"has_video"`
	VideoMime   string           `json:"video_mime"`
	Careers     []CareerEntry    `json:"careers"`
	References  []RefSnap        `json:"references"`
	Documents   []DocSnap        `json:"documents"`
	HTML        string           `json:"html,omitempty"`
}

type AnalyticsBundle struct {
	Range          string // 7 | 30 | 90 | all
	QRFilterID     int64  // 0 = all
	TotalScans     int
	QRCount        int
	SessionCount   int
	UniqueVisitors int
	AvgDwellMs     int
	MedianDwellMs  int
	DocViews       int
	DocDownloads   int
	DocClicks      int // views + downloads
	Devices        DeviceCounts
	Daily          []DailyStat
	Recent         []ActivityItem
	QRs            []QrCode
	DocStats       []DocEventStat
}

type DailyStat struct {
	Date      string // YYYY-MM-DD
	Scans     int
	Sessions  int
	DocClicks int
}

type ActivityItem struct {
	Kind       string // scan | session | doc
	Label      string
	Detail     string
	QRID       int64
	QRLabel    string
	OccurredAt time.Time
}

type DocEventStat struct {
	DocID     string
	DocTitle  string
	Views     int
	Downloads int
	Total     int
}

type ApplicationProof struct {
	ID            int64
	ApplicationID int64
	ProfileID     int64
	Title         string
	FilePath      string
	MimeType      string
	SizeBytes     int64
	IsImage       bool
	CreatedAt     time.Time
}

type Application struct {
	ID             int64
	ProfileID      int64
	Company        string
	Position       string
	Status         string // entwurf | beworben | gespraech | angebot | absage | zurueckgezogen
	AppliedAt      string // YYYY-MM-DD or free date
	FollowUpAt     string
	SourceType     string // qr | portal | direct | agency | network | other
	SourceDetail   string
	QRCodeID       int64
	QRCodeLabel    string // joined from qr_codes
	QRCopyCode     string // joined from qr_codes
	JobURL         string
	CoverLetter    string
	JobDescription string
	ContactName    string
	ContactEmail   string
	ContactPhone   string
	ContactAddress string
	IsAmtRequired  bool
	AmtStatus      string // offen | nachgewiesen | nicht_noetig
	AmtNote        string
	Notes          string
	EmployerRating int
	EmployerNotes  string
	CreatedAt      time.Time
	UpdatedAt      time.Time
	Proofs         []ApplicationProof
}

// JobMatch contains the explainable, rule-based overlap between a profile and
// an imported job description.
type JobMatch struct {
	Score   int
	Matches []string
}

type ApplicationEvent struct {
	ID            int64
	ApplicationID int64
	ProfileID     int64
	Kind          string
	Detail        string
	CreatedAt     time.Time
}

type CoverTemplate struct {
	ID        int64
	ProfileID int64
	Title     string
	Kind      string // vorlage | baustein
	Subject   string
	Body      string
	SortOrder int
	CreatedAt time.Time
	UpdatedAt time.Time
}
