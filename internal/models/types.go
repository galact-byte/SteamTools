package models

type AccountDTO struct {
	ID        string `json:"id"`
	Label     string `json:"label"`
	SteamID   string `json:"steamId"`
	Region    string `json:"region"`
	HasWebKey bool   `json:"hasWebKey"`
	IsActive  bool   `json:"isActive"`
	Level     int    `json:"level"`
	GameCount int    `json:"gameCount"`
	CachedAt  string `json:"cachedAt"`
	SteamName string `json:"steamName"`
}

// LocalSteamAccountDTO 是从本机 Steam 登录记录中发现的可导入账号。
type LocalSteamAccountDTO struct {
	SteamID      string `json:"steamId"`
	AccountName  string `json:"accountName"`
	PersonaName  string `json:"personaName"`
	LastLogin    string `json:"lastLogin"`
	AlreadyAdded bool   `json:"alreadyAdded"`
}

// LocalSteamAccountsResult 包裹导入探测结果。探测失败不是错误，
// 而是 Available=false + Message，前端据此静默降级到手动输入。
type LocalSteamAccountsResult struct {
	Available bool                   `json:"available"`
	Message   string                 `json:"message"`
	Accounts  []LocalSteamAccountDTO `json:"accounts"`
}

// ImportLocalAccountRequest 是一条待导入记录。地区在本机 Steam 文件里查不到
// （loginusers.vdf 与 localconfig.vdf 的 country 均为空），因此由用户在导入
// 界面逐个指定，Region 为空时回落默认区。
type ImportLocalAccountRequest struct {
	SteamID string `json:"steamId"`
	Region  string `json:"region"`
}

// ImportLocalAccountsResult 报告批量导入的结果。
type ImportLocalAccountsResult struct {
	Imported int      `json:"imported"`
	Skipped  int      `json:"skipped"`
	Failed   []string `json:"failed,omitempty"`
}

type AccountExportItem struct {
	Label     string `json:"label"`
	SteamID   string `json:"steamId"`
	Region    string `json:"region"`
	WebKey    string `json:"webKey,omitempty"`
	WebKeyEnc string `json:"webKeyEnc,omitempty"`
}

type AccountsBackupCrypto struct {
	Alg  string `json:"alg"`
	KDF  string `json:"kdf"`
	Iter int    `json:"iter"`
	Salt string `json:"salt"`
}

type AccountsExportDTO struct {
	Version  int                   `json:"version"`
	Exported string                `json:"exported"`
	Crypto   *AccountsBackupCrypto `json:"crypto,omitempty"`
	Accounts []AccountExportItem   `json:"accounts"`
}

type AccountsImportResult struct {
	Added   int      `json:"added"`
	Updated int      `json:"updated"`
	Skipped int      `json:"skipped"`
	Errors  []string `json:"errors"`
}

type AccountsStateDTO struct {
	Accounts        []AccountDTO `json:"accounts"`
	ActiveAccountID string       `json:"activeAccountId"`
}

type PlayerProfile struct {
	SteamID     string `json:"steamId"`
	PersonaName string `json:"personaName"`
	AvatarFull  string `json:"avatarFull"`
	TimeCreated string `json:"timeCreated"`
	OnlineState string `json:"onlineState"`
	IsPublic    bool   `json:"isPublic"`
}

type ProfileResult struct {
	Profile PlayerProfile `json:"profile"`
	Warning string        `json:"warning"`
}

type ResolveVanityResult struct {
	SteamID string `json:"steamId"`
	Vanity  string `json:"vanity"`
}

type BadgeItem struct {
	BadgeID         int    `json:"badgeId"`
	AppID           int    `json:"appId,omitempty"`
	Level           int    `json:"level"`
	XP              int    `json:"xp"`
	CompletionTime  string `json:"completionTime"`
	Scarcity        int    `json:"scarcity,omitempty"`
	BorderColor     int    `json:"borderColor,omitempty"`
	CommunityItemID string `json:"communityItemId,omitempty"`
}

type BadgesResult struct {
	PlayerLevel                int         `json:"playerLevel"`
	PlayerXP                   int         `json:"playerXp"`
	PlayerXPNeededToLevelUp    int         `json:"playerXpNeededToLevelUp"`
	PlayerXPNeededCurrentLevel int         `json:"playerXpNeededCurrentLevel"`
	Badges                     []BadgeItem `json:"badges"`
	Count                      int         `json:"count"`
	Warning                    string      `json:"warning"`
}

type SteamLevelResult struct {
	SteamID     string `json:"steamId"`
	PlayerLevel int    `json:"playerLevel"`
}

type AchievementItem struct {
	APIName     string  `json:"apiName"`
	DisplayName string  `json:"displayName"`
	Description string  `json:"description"`
	Icon        string  `json:"icon"`
	IconGray    string  `json:"iconGray"`
	Hidden      bool    `json:"hidden"`
	Achieved    bool    `json:"achieved"`
	UnlockTime  string  `json:"unlockTime"`
	Percent     float64 `json:"percent"`
	Rare        bool    `json:"rare"`
}

type AchievementsResult struct {
	AppID         int               `json:"appId"`
	GameName      string            `json:"gameName"`
	Achievements  []AchievementItem `json:"achievements"`
	UnlockedCount int               `json:"unlockedCount"`
	TotalCount    int               `json:"totalCount"`
	Warning       string            `json:"warning"`
}

type FriendItem struct {
	SteamID     string `json:"steamId"`
	PersonaName string `json:"personaName"`
	AvatarFull  string `json:"avatarFull"`
}

type FriendsResult struct {
	Friends []FriendItem `json:"friends"`
	Count   int          `json:"count"`
	Warning string       `json:"warning"`
}

type GameBanItem struct {
	AppID    int    `json:"appId"`
	Name     string `json:"name"`
	BanType  string `json:"banType"`
	BanStart string `json:"banStart"`
}

type BanInfo struct {
	SteamID          string        `json:"steamId"`
	PersonaName      string        `json:"personaName"`
	CommunityBanned  bool          `json:"communityBanned"`
	VACBanned        bool          `json:"vacBanned"`
	NumberOfVACBans  int           `json:"numberOfVacBans"`
	DaysSinceLastBan int           `json:"daysSinceLastBan"`
	NumberOfGameBans int           `json:"numberOfGameBans"`
	EconomyBan       string        `json:"economyBan"`
	GameBans         []GameBanItem `json:"gameBans"`
	CachedAt         string        `json:"cachedAt"`
}

type BansResult struct {
	Ban       BanInfo `json:"ban"`
	Warning   string  `json:"warning"`
	FromCache bool    `json:"fromCache"`
}

type AppDetailItem struct {
	AppID           int    `json:"appId"`
	Name            string `json:"name"`
	HeaderImage     string `json:"headerImage"`
	Price           string `json:"price"`
	PriceCents      int    `json:"priceCents"`
	Currency        string `json:"currency"`
	InitialPrice    string `json:"initialPrice"`
	InitialCents    int    `json:"initialCents"`
	DiscountPercent int    `json:"discountPercent"`
	IsDiscounted    bool   `json:"isDiscounted"`
	IsFree          bool   `json:"isFree"`
	PriceFailed     bool   `json:"priceFailed"`
	Unsupported     bool   `json:"unsupported"`
	FailReason      string `json:"failReason"`
	FailKind        string `json:"failKind,omitempty"`
	CachedAt        string `json:"cachedAt"`
	Pending         bool   `json:"pending"`
}

type AppDetailsResult struct {
	Items   []AppDetailItem `json:"items"`
	Count   int             `json:"count"`
	Warning string          `json:"warning"`
	Kind    string          `json:"kind,omitempty"`
}

type OwnedGameItem struct {
	AppID            int    `json:"appId"`
	Name             string `json:"name"`
	PlaytimeForever  int    `json:"playtimeForever"`
	ImgIconURL       string `json:"imgIconUrl"`
	LastPlayed       string `json:"lastPlayed"`
	RtimeLastPlayed  int    `json:"rtimeLastPlayed"`
	ParentAppID      int    `json:"parentAppId"`
	IsFree           bool   `json:"isFree"`
	Price            string `json:"price"`
	PriceCents       int    `json:"priceCents"`
	Currency         string `json:"currency"`
	InitialPrice     string `json:"initialPrice"`
	InitialCents     int    `json:"initialCents"`
	DiscountPercent  int    `json:"discountPercent"`
	IsDiscounted     bool   `json:"isDiscounted"`
	PriceFailed      bool   `json:"priceFailed"`
	Unsupported      bool   `json:"unsupported"`
	StoreFailReason  string `json:"storeFailReason"`
	StoreCachedAt    string `json:"storeCachedAt"`
	TotalReviews     int    `json:"totalReviews"`
	TotalPositive    int    `json:"totalPositive"`
	TotalNegative    int    `json:"totalNegative"`
	PositivePercent  string `json:"positivePercent"`
	ReviewFailed     bool   `json:"reviewFailed"`
	ReviewFailReason string `json:"reviewFailReason"`
	ReviewCachedAt   string `json:"reviewCachedAt"`
	Region           string `json:"region"`
}

type OwnedGamesResult struct {
	Games          []OwnedGameItem `json:"games"`
	Count          int             `json:"count"`
	Warning        string          `json:"warning"`
	Region         string          `json:"region,omitempty"`
	ExportedAt     string          `json:"exportedAt,omitempty"`
	IncludeStore   bool            `json:"includeStore,omitempty"`
	IncludeReviews bool            `json:"includeReviews,omitempty"`
}

type WishlistItem struct {
	AppID           int    `json:"appId"`
	Name            string `json:"name"`
	Priority        int    `json:"priority"`
	DateAdded       int    `json:"dateAdded"`
	Price           string `json:"price"`
	PriceCents      int    `json:"priceCents"`
	Currency        string `json:"currency"`
	DiscountPercent int    `json:"discountPercent"`
	IsDiscounted    bool   `json:"isDiscounted"`
	IsFree          bool   `json:"isFree"`
	PriceFailed     bool   `json:"priceFailed"`
	Unsupported     bool   `json:"unsupported"`
	FailReason      string `json:"failReason,omitempty"`
	FailKind        string `json:"failKind,omitempty"`
}

type WishlistResult struct {
	Items   []WishlistItem `json:"items"`
	Count   int            `json:"count"`
	Warning string         `json:"warning"`
}

type RecentGameItem struct {
	AppID           int    `json:"appId"`
	Name            string `json:"name"`
	Playtime2Weeks  int    `json:"playtime2Weeks"`
	PlaytimeForever int    `json:"playtimeForever"`
	ImgIconURL      string `json:"imgIconUrl"`
}

type RecentGamesResult struct {
	Games   []RecentGameItem `json:"games"`
	Count   int              `json:"count"`
	Warning string           `json:"warning"`
}

type StatItem struct {
	Name  string `json:"name"`
	Value string `json:"value"`
}

type GameStatsResult struct {
	AppID    int        `json:"appId"`
	GameName string     `json:"gameName"`
	Stats    []StatItem `json:"stats"`
	Count    int        `json:"count"`
	Warning  string     `json:"warning"`
}

type NewsItem struct {
	Image    string `json:"image"`
	Title    string `json:"title"`
	URL      string `json:"url"`
	Author   string `json:"author"`
	Summary  string `json:"summary"`
	Date     string `json:"date"`
	FeedName string `json:"feedName"`
}

type NewsResult struct {
	AppID        int        `json:"appId"`
	Items        []NewsItem `json:"items"`
	Count        int        `json:"count"`
	Warning      string     `json:"warning"`
	CachedAt     string     `json:"cachedAt"`
	FromCache    bool       `json:"fromCache"`
	CacheExpired bool       `json:"cacheExpired"`
}

type PlayersOnlineResult struct {
	AppID       int    `json:"appId"`
	PlayerCount int    `json:"playerCount"`
	Warning     string `json:"warning"`
}

type SteamChartItem struct {
	Rank           int    `json:"rank"`
	AppID          int    `json:"appId"`
	Name           string `json:"name"`
	CurrentPlayers int    `json:"currentPlayers"`
	PeakPlayers    int    `json:"peakPlayers"`
	Tags           string `json:"tags"`
	HasCurrent     bool   `json:"hasCurrent"`
	HasPeak        bool   `json:"hasPeak"`
}

type SteamChartBoard struct {
	ID    string           `json:"id"`
	Title string           `json:"title"`
	Items []SteamChartItem `json:"items"`
}

type SteamChartsResult struct {
	Boards       []SteamChartBoard `json:"boards"`
	CachedAt     string            `json:"cachedAt"`
	FromCache    bool              `json:"fromCache"`
	CacheExpired bool              `json:"cacheExpired"`
	Warning      string            `json:"warning"`
}

type AppReviewItem struct {
	AppID           int    `json:"appId"`
	TotalReviews    int    `json:"totalReviews"`
	TotalPositive   int    `json:"totalPositive"`
	TotalNegative   int    `json:"totalNegative"`
	PositivePercent string `json:"positivePercent"`
	ReviewScore     string `json:"reviewScore"`
	ReviewFailed    bool   `json:"reviewFailed"`
	FailReason      string `json:"failReason"`
	FailKind        string `json:"failKind,omitempty"`
	CachedAt        string `json:"cachedAt"`
	Pending         bool   `json:"pending"`
}

type AppReviewsResult struct {
	Items   []AppReviewItem `json:"items"`
	Count   int             `json:"count"`
	Warning string          `json:"warning"`
	Kind    string          `json:"kind,omitempty"`
}

type CompareAccountStatus struct {
	SteamID   string `json:"steamId"`
	Label     string `json:"label"`
	Region    string `json:"region"`
	Status    string `json:"status"`
	Message   string `json:"message"`
	GameCount int    `json:"gameCount"`
}

type CompareAccountCell struct {
	SteamID         string `json:"steamId"`
	PlaytimeForever int    `json:"playtimeForever"`
	LastPlayed      string `json:"lastPlayed"`
	HasGame         bool   `json:"hasGame"`
	Price           string `json:"price"`
	PriceCents      int    `json:"priceCents"`
	Currency        string `json:"currency"`
	IsFree          bool   `json:"isFree"`
	PriceFailed     bool   `json:"priceFailed"`
}

type CompareGameRow struct {
	AppID            int                  `json:"appId"`
	Name             string               `json:"name"`
	Cells            []CompareAccountCell `json:"cells"`
	Highlight        bool                 `json:"highlight"`
	HighlightSteamID string               `json:"highlightSteamId"`
	HighlightReason  string               `json:"highlightReason"`
}

type CompareExclusiveBlock struct {
	SteamID string           `json:"steamId"`
	Label   string           `json:"label"`
	Games   []CompareGameRow `json:"games"`
}

type LibraryCompareResult struct {
	Accounts     []CompareAccountStatus  `json:"accounts"`
	ValidIDs     []string                `json:"validIds"`
	Intersection []CompareGameRow        `json:"intersection"`
	Exclusive    []CompareExclusiveBlock `json:"exclusive"`
	Union        []CompareGameRow        `json:"union"`
	Messages     []string                `json:"messages"`
}

type WishlistAccountCell struct {
	SteamID         string `json:"steamId"`
	HasGame         bool   `json:"hasGame"`
	Priority        int    `json:"priority"`
	DateAdded       int    `json:"dateAdded"`
	Price           string `json:"price"`
	PriceCents      int    `json:"priceCents"`
	Currency        string `json:"currency"`
	DiscountPercent int    `json:"discountPercent"`
	IsDiscounted    bool   `json:"isDiscounted"`
	IsFree          bool   `json:"isFree"`
	PriceFailed     bool   `json:"priceFailed"`
}

type WishlistCompareRow struct {
	AppID           int                   `json:"appId"`
	Name            string                `json:"name"`
	Price           string                `json:"price"`
	PriceCents      int                   `json:"priceCents"`
	Currency        string                `json:"currency"`
	DiscountPercent int                   `json:"discountPercent"`
	IsDiscounted    bool                  `json:"isDiscounted"`
	IsFree          bool                  `json:"isFree"`
	PriceFailed     bool                  `json:"priceFailed"`
	Unsupported     bool                  `json:"unsupported"`
	FailKind        string                `json:"failKind,omitempty"`
	FailReason      string                `json:"failReason,omitempty"`
	Cells           []WishlistAccountCell `json:"cells"`
}

type WishlistExclusiveBlock struct {
	SteamID string               `json:"steamId"`
	Label   string               `json:"label"`
	Items   []WishlistCompareRow `json:"items"`
}

type WishlistCompareResult struct {
	Accounts     []CompareAccountStatus   `json:"accounts"`
	ValidIDs     []string                 `json:"validIds"`
	Intersection []WishlistCompareRow     `json:"intersection"`
	Exclusive    []WishlistExclusiveBlock `json:"exclusive"`
	Union        []WishlistCompareRow     `json:"union"`
	Messages     []string                 `json:"messages"`
}

type PlaytimeAccountSummary struct {
	SteamID       string `json:"steamId"`
	Label         string `json:"label"`
	PersonaName   string `json:"personaName"`
	GameCount     int    `json:"gameCount"`
	TotalPlaytime int    `json:"totalPlaytime"`
	Status        string `json:"status"`
	Message       string `json:"message"`
}

type PlaytimeGameRow struct {
	AppID         int                  `json:"appId"`
	Name          string               `json:"name"`
	TotalPlaytime int                  `json:"totalPlaytime"`
	Cells         []CompareAccountCell `json:"cells"`
}

type PlaytimeStatsResult struct {
	Accounts          []PlaytimeAccountSummary `json:"accounts"`
	ValidIDs          []string                 `json:"validIds"`
	TotalPlaytimeAll  int                      `json:"totalPlaytimeAll"`
	TopGames          []PlaytimeGameRow        `json:"topGames"`
	PerGameComparison []PlaytimeGameRow        `json:"perGameComparison"`
	Messages          []string                 `json:"messages"`
}

type AchievementAccountResult struct {
	SteamID       string            `json:"steamId"`
	Label         string            `json:"label"`
	PersonaName   string            `json:"personaName"`
	UnlockedCount int               `json:"unlockedCount"`
	TotalCount    int               `json:"totalCount"`
	Status        string            `json:"status"`
	Message       string            `json:"message"`
	Missing       []AchievementItem `json:"missing"`
}

type AchievementCompareResult struct {
	AppID          int                        `json:"appId"`
	GameName       string                     `json:"gameName"`
	Accounts       []AchievementAccountResult `json:"accounts"`
	ValidIDs       []string                   `json:"validIds"`
	CommonUnlocked []AchievementItem          `json:"commonUnlocked"`
	Skipped        bool                       `json:"skipped"`
	SkipReason     string                     `json:"skipReason"`
	Messages       []string                   `json:"messages"`
}

type AccountInspectRow struct {
	SteamID          string `json:"steamId"`
	Label            string `json:"label"`
	PersonaName      string `json:"personaName"`
	PlayerLevel      int    `json:"playerLevel"`
	GameCount        int    `json:"gameCount"`
	VACBanned        bool   `json:"vacBanned"`
	NumberOfVACBans  int    `json:"numberOfVacBans"`
	NumberOfGameBans int    `json:"numberOfGameBans"`
	TimeCreated      string `json:"timeCreated"`
	IsPublic         bool   `json:"isPublic"`
	Status           string `json:"status"`
	Message          string `json:"message"`
}

type AccountInspectResult struct {
	Rows     []AccountInspectRow `json:"rows"`
	Messages []string            `json:"messages"`
}

type FriendCompareRow struct {
	SteamID     string   `json:"steamId"`
	PersonaName string   `json:"personaName"`
	AvatarFull  string   `json:"avatarFull"`
	InAccounts  []string `json:"inAccounts"`
}

type FriendsExclusiveBlock struct {
	SteamID string             `json:"steamId"`
	Label   string             `json:"label"`
	Friends []FriendCompareRow `json:"friends"`
}

type FriendsCompareResult struct {
	Accounts  []CompareAccountStatus  `json:"accounts"`
	ValidIDs  []string                `json:"validIds"`
	Common    []FriendCompareRow      `json:"common"`
	Exclusive []FriendsExclusiveBlock `json:"exclusive"`
	Union     []FriendCompareRow      `json:"union"`
	Messages  []string                `json:"messages"`
}

type AppGenreItem struct {
	AppID      int      `json:"appId"`
	Name       string   `json:"name"`
	Genres     []string `json:"genres"`
	CachedAt   string   `json:"cachedAt"`
	Failed     bool     `json:"failed"`
	FailReason string   `json:"failReason"`
	FailKind   string   `json:"failKind,omitempty"`
}

type AppGenresResult struct {
	Items   []AppGenreItem `json:"items"`
	Count   int            `json:"count"`
	Warning string         `json:"warning"`
	Kind    string         `json:"kind,omitempty"`
}

type OverviewAccount struct {
	AccountID     string `json:"accountId"`
	Label         string `json:"label"`
	PersonaName   string `json:"personaName"`
	PlayerLevel   int    `json:"playerLevel"`
	GameCount     int    `json:"gameCount"`
	TotalPlaytime int    `json:"totalPlaytime"`
	VACBanned     bool   `json:"vacBanned"`
	IsPublic      bool   `json:"isPublic"`
	Status        string `json:"status"`
	Message       string `json:"message"`
}

type AccountsOverviewResult struct {
	Accounts      []OverviewAccount `json:"accounts"`
	AccountCount  int               `json:"accountCount"`
	TotalGames    int               `json:"totalGames"`
	TotalPlaytime int               `json:"totalPlaytime"`
	Messages      []string          `json:"messages"`
}

type TableExportDTO struct {
	FileName string     `json:"fileName"`
	Headers  []string   `json:"headers"`
	Rows     [][]string `json:"rows"`
}

type TableSheetDTO struct {
	Name    string     `json:"name"`
	Headers []string   `json:"headers"`
	Rows    [][]string `json:"rows"`
}

type TableSheetsDTO struct {
	FileName string          `json:"fileName"`
	Sheets   []TableSheetDTO `json:"sheets"`
}

type ExchangeRatesDTO struct {
	Rates     map[string]float64 `json:"rates"`
	Manual    map[string]float64 `json:"manual"`
	UpdatedAt string             `json:"updatedAt"`
	Source    string             `json:"source"`
	Warning   string             `json:"warning"`
	Requested []string           `json:"requested"`
	Failed    []string           `json:"failed"`
}

type NetworkSettingsDTO struct {
	Enabled    bool   `json:"enabled"`
	Mode       string `json:"mode"`
	ProxyURL   string `json:"proxyUrl"`
	ProxyLabel string `json:"proxyLabel"`
	TimeoutSec int    `json:"timeoutSec"`
}

type ProxyTestResult struct {
	OK      bool   `json:"ok"`
	Proxy   string `json:"proxy"`
	Message string `json:"message"`
}

type ClearCacheKinds struct {
	Store       bool `json:"store"`
	Wishlist    bool `json:"wishlist"`
	Review      bool `json:"review"`
	Genre       bool `json:"genre"`
	FailClass   bool `json:"failClass"`
	Query       bool `json:"query"`
	Browse      bool `json:"browse"`
	News        bool `json:"news"`
	Charts      bool `json:"charts"`
	Humble      bool `json:"humble"`
	Hikari      bool `json:"hikari"`
	SteamGal    bool `json:"steamgal"`
	Dlsite      bool `json:"dlsite"`
	BannedGames bool `json:"bannedgames"`
}

type CacheKindStats struct {
	Store       int `json:"store"`
	Wishlist    int `json:"wishlist"`
	Review      int `json:"review"`
	Genre       int `json:"genre"`
	FailClass   int `json:"failClass"`
	Query       int `json:"query"`
	Browse      int `json:"browse"`
	News        int `json:"news"`
	Charts      int `json:"charts"`
	Humble      int `json:"humble"`
	Hikari      int `json:"hikari"`
	SteamGal    int `json:"steamgal"`
	Dlsite      int `json:"dlsite"`
	BannedGames int `json:"bannedgames"`
}

type EggSettings struct {
	ShowLabNav  bool            `json:"showLabNav"`
	LabNav      map[string]bool `json:"labNav"`
	DebugMode   bool            `json:"debugMode"`
	AdultAck    bool            `json:"adultAck"`
	AdultUnlock bool            `json:"adultUnlock"`
	Pinned      bool            `json:"pinned"`
	Found       bool            `json:"found"`
}

type StoreBrowseItem struct {
	AppID           int    `json:"appId"`
	Name            string `json:"name"`
	Capsule         string `json:"capsule"`
	Price           string `json:"price"`
	PriceCents      int    `json:"priceCents"`
	InitialPrice    string `json:"initialPrice"`
	InitialCents    int    `json:"initialCents"`
	DiscountPercent int    `json:"discountPercent"`
	Currency        string `json:"currency"`
	IsFree          bool   `json:"isFree"`
}

type StoreBrowseFeaturedResult struct {
	Specials     []StoreBrowseItem `json:"specials"`
	TopSellers   []StoreBrowseItem `json:"topSellers"`
	NewReleases  []StoreBrowseItem `json:"newReleases"`
	ComingSoon   []StoreBrowseItem `json:"comingSoon"`
	CachedAt     string            `json:"cachedAt"`
	FromCache    bool              `json:"fromCache"`
	CacheExpired bool              `json:"cacheExpired"`
	Warning      string            `json:"warning"`
}

type StoreBrowseQuery struct {
	Term        string `json:"term"`
	CC          string `json:"cc"`
	Lang        string `json:"lang"`
	Start       int    `json:"start"`
	TagIDs      string `json:"tagIds"`
	MaxPrice    string `json:"maxPrice"`
	Specials    bool   `json:"specials"`
	HideFree    bool   `json:"hideFree"`
	Category1   string `json:"category1"`
	Filter      string `json:"filter"`
	AdultOnly   bool   `json:"adultOnly"`
	ChineseOnly bool   `json:"chineseOnly"`
	Force       bool   `json:"force"`
}

type StoreBrowseSearchResult struct {
	Items        []StoreBrowseItem `json:"items"`
	Total        int               `json:"total"`
	Start        int               `json:"start"`
	Count        int               `json:"count"`
	CachedAt     string            `json:"cachedAt"`
	FromCache    bool              `json:"fromCache"`
	CacheExpired bool              `json:"cacheExpired"`
	Warning      string            `json:"warning"`
}

type StoreBrowseDetailResult struct {
	AppID       int      `json:"appId"`
	Name        string   `json:"name"`
	HeaderImage string   `json:"headerImage"`
	Summary     string   `json:"summary"`
	Screenshots []string `json:"screenshots"`
	Dlc         []int    `json:"dlc"`
	Price       string   `json:"price"`
	StoreURL    string   `json:"storeUrl"`
	Warning     string   `json:"warning"`
	FromCache   bool     `json:"fromCache"`
}

type StoreBrowseTag struct {
	ID     int    `json:"id"`
	Name   string `json:"name"`
	NameEn string `json:"nameEn"`
}

type StoreBrowseTagListResult struct {
	Tags         []StoreBrowseTag `json:"tags"`
	CachedAt     string           `json:"cachedAt"`
	FromCache    bool             `json:"fromCache"`
	CacheExpired bool             `json:"cacheExpired"`
	Warning      string           `json:"warning"`
}

type HumbleBundleItem struct {
	MachineName string   `json:"machineName"`
	Name        string   `json:"name"`
	URL         string   `json:"url"`
	Path        string   `json:"path"`
	Image       string   `json:"image"`
	Blurb       string   `json:"blurb"`
	Highlights  []string `json:"highlights"`
	StartAt     string   `json:"startAt"`
	EndAt       string   `json:"endAt"`
	Sold        int      `json:"sold"`
}

type HumbleBundleListResult struct {
	Items        []HumbleBundleItem `json:"items"`
	CachedAt     string             `json:"cachedAt"`
	FromCache    bool               `json:"fromCache"`
	CacheExpired bool               `json:"cacheExpired"`
	Warning      string             `json:"warning"`
}

type HumbleBundleGame struct {
	Name        string `json:"name"`
	MachineName string `json:"machineName"`
}

type HumbleBundleTier struct {
	ID       string             `json:"id"`
	Header   string             `json:"header"`
	Price    string             `json:"price"`
	Currency string             `json:"currency"`
	Items    []HumbleBundleGame `json:"items"`
}

type HumbleBundleDetailResult struct {
	MachineName  string             `json:"machineName"`
	Name         string             `json:"name"`
	URL          string             `json:"url"`
	Path         string             `json:"path"`
	EndAt        string             `json:"endAt"`
	MSRP         string             `json:"msrp"`
	MinPrice     string             `json:"minPrice"`
	Tiers        []HumbleBundleTier `json:"tiers"`
	CachedAt     string             `json:"cachedAt"`
	FromCache    bool               `json:"fromCache"`
	CacheExpired bool               `json:"cacheExpired"`
	Warning      string             `json:"warning"`
}

type HikariShopItem struct {
	Slug   string `json:"slug"`
	Name   string `json:"name"`
	URL    string `json:"url"`
	Image  string `json:"image"`
	Status string `json:"status"`
	Price  string `json:"price"`
	Brand  string `json:"brand"`
}

type HikariShopListResult struct {
	Items        []HikariShopItem `json:"items"`
	CachedAt     string           `json:"cachedAt"`
	FromCache    bool             `json:"fromCache"`
	CacheExpired bool             `json:"cacheExpired"`
	Warning      string           `json:"warning"`
}

type HikariShopDetailResult struct {
	Slug         string `json:"slug"`
	Name         string `json:"name"`
	URL          string `json:"url"`
	Image        string `json:"image"`
	Status       string `json:"status"`
	Price        string `json:"price"`
	Genre        string `json:"genre"`
	Maker        string `json:"maker"`
	Publisher    string `json:"publisher"`
	Release      string `json:"release"`
	Intro        string `json:"intro"`
	OfficialURL  string `json:"officialUrl"`
	CachedAt     string `json:"cachedAt"`
	FromCache    bool   `json:"fromCache"`
	CacheExpired bool   `json:"cacheExpired"`
	Warning      string `json:"warning"`
}

type SteamGalItem struct {
	Slug     string `json:"slug"`
	Name     string `json:"name"`
	URL      string `json:"url"`
	Image    string `json:"image"`
	Blurb    string `json:"blurb"`
	Maker    string `json:"maker"`
	Review   string `json:"review"`
	Price    string `json:"price"`
	Original string `json:"original"`
	Discount string `json:"discount"`
	AppID    int    `json:"appId"`
}

type SteamGalListResult struct {
	Kind         string         `json:"kind"`
	Page         int            `json:"page"`
	Pages        int            `json:"pages"`
	Items        []SteamGalItem `json:"items"`
	CachedAt     string         `json:"cachedAt"`
	FromCache    bool           `json:"fromCache"`
	CacheExpired bool           `json:"cacheExpired"`
	Warning      string         `json:"warning"`
}

type SteamGalDetailResult struct {
	Slug         string `json:"slug"`
	Name         string `json:"name"`
	URL          string `json:"url"`
	Image        string `json:"image"`
	AppID        int    `json:"appId"`
	SteamURL     string `json:"steamUrl"`
	Price        string `json:"price"`
	Lowest       string `json:"lowest"`
	Alias        string `json:"alias"`
	Review       string `json:"review"`
	Maker        string `json:"maker"`
	Intro        string `json:"intro"`
	CachedAt     string `json:"cachedAt"`
	FromCache    bool   `json:"fromCache"`
	CacheExpired bool   `json:"cacheExpired"`
	Warning      string `json:"warning"`
}

type DlsiteListQuery struct {
	Kind  string `json:"kind"`
	Site  string `json:"site"`
	Term  string `json:"term"`
	Order string `json:"order"`
	Page  int    `json:"page"`
}

type DlsiteItem struct {
	WorkNo   string `json:"workNo"`
	Name     string `json:"name"`
	URL      string `json:"url"`
	Image    string `json:"image"`
	Maker    string `json:"maker"`
	MakerID  string `json:"makerId"`
	Price    string `json:"price"`
	Original string `json:"original"`
	Discount string `json:"discount"`
	Rating   string `json:"rating"`
	DLCount  string `json:"dlCount"`
	Release  string `json:"release"`
	WorkType string `json:"workType"`
	Age      string `json:"age"`
	Rank     int    `json:"rank"`
	OnSale   bool   `json:"onSale"`
	Site     string `json:"site"`
}

type DlsiteListResult struct {
	Kind         string       `json:"kind"`
	Site         string       `json:"site"`
	Term         string       `json:"term"`
	Order        string       `json:"order"`
	Page         int          `json:"page"`
	Pages        int          `json:"pages"`
	Items        []DlsiteItem `json:"items"`
	CachedAt     string       `json:"cachedAt"`
	FromCache    bool         `json:"fromCache"`
	CacheExpired bool         `json:"cacheExpired"`
	Warning      string       `json:"warning"`
}

type DlsiteProductResult struct {
	WorkNo       string   `json:"workNo"`
	Name         string   `json:"name"`
	URL          string   `json:"url"`
	Image        string   `json:"image"`
	Samples      []string `json:"samples"`
	Maker        string   `json:"maker"`
	MakerID      string   `json:"makerId"`
	Price        string   `json:"price"`
	Original     string   `json:"original"`
	Discount     string   `json:"discount"`
	Rating       string   `json:"rating"`
	RateCount    string   `json:"rateCount"`
	DLCount      string   `json:"dlCount"`
	Release      string   `json:"release"`
	WorkType     string   `json:"workType"`
	Age          string   `json:"age"`
	Site         string   `json:"site"`
	Intro        string   `json:"intro"`
	Genres       []string `json:"genres"`
	VoiceBy      []string `json:"voiceBy"`
	IllustBy     []string `json:"illustBy"`
	ScenarioBy   []string `json:"scenarioBy"`
	OnSale       bool     `json:"onSale"`
	CachedAt     string   `json:"cachedAt"`
	FromCache    bool     `json:"fromCache"`
	CacheExpired bool     `json:"cacheExpired"`
	Warning      string   `json:"warning"`
}

type BannedGameItem struct {
	ID               string   `json:"id"`
	AppID            int      `json:"appId"`
	Name             string   `json:"name"`
	Developer        string   `json:"developer"`
	Publisher        string   `json:"publisher"`
	Status           string   `json:"status"`
	Date             string   `json:"date"`
	Notes            string   `json:"notes,omitempty"`
	AltNames         []string `json:"altNames,omitempty"`
	HeaderImage      string   `json:"headerImage,omitempty"`
	CapsuleImage     string   `json:"capsuleImage,omitempty"`
	LibraryImage     string   `json:"libraryImage,omitempty"`
	LogoImage        string   `json:"logoImage,omitempty"`
	PageBgImage      string   `json:"pageBgImage,omitempty"`
	HeroCapsuleImage string   `json:"heroCapsuleImage,omitempty"`
	LibraryHeroImage string   `json:"libraryHeroImage,omitempty"`
	Screenshots      []string `json:"screenshots,omitempty"`
	Videos           []string `json:"videos,omitempty"`
	Links            []string `json:"links,omitempty"`
	SteamURL         string   `json:"steamUrl,omitempty"`
	SourceURL        string   `json:"sourceUrl,omitempty"`
}

type BannedGamesResult struct {
	Items        []BannedGameItem `json:"items"`
	Total        int              `json:"total"`
	Removed      int              `json:"removed"`
	Unreleased   int              `json:"unreleased"`
	Unpublished  int              `json:"unpublished"`
	Delisted     int              `json:"delisted"`
	Available    int              `json:"available"`
	CachedAt     string           `json:"cachedAt"`
	FromCache    bool             `json:"fromCache"`
	CacheExpired bool             `json:"cacheExpired"`
	Warning      string           `json:"warning"`
}

type BannedGameDetailResult struct {
	BannedGameItem
	CachedAt     string `json:"cachedAt"`
	FromCache    bool   `json:"fromCache"`
	CacheExpired bool   `json:"cacheExpired"`
	Warning      string `json:"warning"`
}

type SteamPyStatusDTO struct {
	HasToken bool `json:"hasToken"`
}

type SteamPyTestResult struct {
	OK      bool   `json:"ok"`
	Message string `json:"message"`
}

type SteamPyGameItem struct {
	GameID      string  `json:"gameId"`
	AppID       int     `json:"appId"`
	Name        string  `json:"name"`
	NameEn      string  `json:"nameEn"`
	Cover       string  `json:"cover"`
	OriPrice    float64 `json:"oriPrice"`
	GamePrice   float64 `json:"gamePrice"`
	HisPrice    float64 `json:"hisPrice"`
	KeyPrice    float64 `json:"keyPrice"`
	KeySales    int     `json:"keySales"`
	KeyDiscount float64 `json:"keyDiscount"`
	SteamURL    string  `json:"steamUrl"`
	Type        string  `json:"type"`
	Languages   string  `json:"languages"`
}

type SteamPySaleItem struct {
	SaleID    string  `json:"saleId"`
	KeyPrice  float64 `json:"keyPrice"`
	Discount  float64 `json:"discount"`
	Stock     int     `json:"stock"`
	Sold      int     `json:"sold"`
	SteamName string  `json:"steamName"`
}

type SteamPyListResult struct {
	Items         []SteamPyGameItem `json:"items"`
	Page          int               `json:"page"`
	TotalPages    int               `json:"totalPages"`
	TotalElements int               `json:"totalElements"`
	Query         string            `json:"query"`
	Warning       string            `json:"warning"`
}

type SteamPyDetailResult struct {
	Game      SteamPyGameItem   `json:"game"`
	Sales     []SteamPySaleItem `json:"sales"`
	SaleTotal int               `json:"saleTotal"`
	Warning   string            `json:"warning"`
}

type SteamPyMatchResult struct {
	AppID   int             `json:"appId"`
	Found   bool            `json:"found"`
	Game    SteamPyGameItem `json:"game"`
	Warning string          `json:"warning"`
}

type SmisExchangeQuery struct {
	Page      int      `json:"page"`
	AppID     string   `json:"appId"`
	Model     int      `json:"model"`
	Platforms []string `json:"platforms"`
	MinPrice  float64  `json:"minPrice"`
	MaxPrice  float64  `json:"maxPrice"`
	MinQty    int      `json:"minQty"`
	MinRate   float64  `json:"minRate"`
	MaxRate   float64  `json:"maxRate"`
	Minutes   int      `json:"minutes"`
}

type SmisPlatQuote struct {
	Platform    string  `json:"platform"`
	SellPrice   float64 `json:"sellPrice"`
	BuyPrice    float64 `json:"buyPrice"`
	ToSteamSell float64 `json:"toSteamSell"`
	ToSteamBuy  float64 `json:"toSteamBuy"`
	SteamToSell float64 `json:"steamToSell"`
	SteamToBuy  float64 `json:"steamToBuy"`
	URL         string  `json:"url"`
}

type SmisExchangeItem struct {
	ID         int             `json:"id"`
	AppID      int             `json:"appId"`
	Name       string          `json:"name"`
	HashName   string          `json:"hashName"`
	Cover      string          `json:"cover"`
	Platform   string          `json:"platform"`
	Ratio      float64         `json:"ratio"`
	SteamPrice float64         `json:"steamPrice"`
	PlatPrice  float64         `json:"platPrice"`
	NetPrice   float64         `json:"netPrice"`
	WeekChange float64         `json:"weekChange"`
	SteamQty   int             `json:"steamQty"`
	Updated    string          `json:"updated"`
	SteamURL   string          `json:"steamUrl"`
	PlatURL    string          `json:"platUrl"`
	Quotes     []SmisPlatQuote `json:"quotes"`
}

type SmisExchangeResult struct {
	Items    []SmisExchangeItem `json:"items"`
	Page     int                `json:"page"`
	PageSize int                `json:"pageSize"`
	LastPage bool               `json:"lastPage"`
	AppID    string             `json:"appId"`
	Model    int                `json:"model"`
	Warning  string             `json:"warning"`
}

type SmisExchangeDetail struct {
	Item      SmisExchangeItem `json:"item"`
	SteamSell float64          `json:"steamSell"`
	SteamBuy  float64          `json:"steamBuy"`
	Warning   string           `json:"warning"`
}

type UpdateCheckResult struct {
	CurrentVersion string `json:"currentVersion"`
	LatestVersion  string `json:"latestVersion"`
	HasUpdate      bool   `json:"hasUpdate"`
	ReleaseURL     string `json:"releaseUrl"`
	Notes          string `json:"notes"`
	PublishedAt    string `json:"publishedAt"`
}
