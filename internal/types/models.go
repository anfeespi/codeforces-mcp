package types

// APIResponse is the generic wrapper for all Codeforces API responses.
type APIResponse[T any] struct {
	Status  string `json:"status"`
	Result  T      `json:"result"`
	Comment string `json:"comment,omitempty"`
}

// User represents a Codeforces user.
type User struct {
	Handle                  string `json:"handle"`
	Email                   string `json:"email,omitempty"`
	VkID                    string `json:"vkId,omitempty"`
	OpenID                  string `json:"openId,omitempty"`
	FirstName               string `json:"firstName,omitempty"`
	LastName                string `json:"lastName,omitempty"`
	Country                 string `json:"country,omitempty"`
	City                    string `json:"city,omitempty"`
	Organization            string `json:"organization,omitempty"`
	Contribution            int    `json:"contribution"`
	Rank                    string `json:"rank"`
	Rating                  int    `json:"rating"`
	MaxRank                 string `json:"maxRank"`
	MaxRating               int    `json:"maxRating"`
	LastOnlineTimeSeconds   int64  `json:"lastOnlineTimeSeconds"`
	RegistrationTimeSeconds int64  `json:"registrationTimeSeconds"`
	FriendOfCount           int    `json:"friendOfCount"`
	Avatar                  string `json:"avatar"`
	TitlePhoto              string `json:"titlePhoto"`
}

// Contest represents a Codeforces contest.
type Contest struct {
	ID                  int    `json:"id"`
	Name                string `json:"name"`
	Type                string `json:"type"` // CF, IOI, ICPC
	Phase               string `json:"phase"` // BEFORE, CODING, PENDING_SYSTEM_TEST, SYSTEM_TEST, FINISHED
	Frozen              bool   `json:"frozen"`
	DurationSeconds     int64  `json:"durationSeconds"`
	StartTimeSeconds    int64  `json:"startTimeSeconds,omitempty"`
	RelativeTimeSeconds int64  `json:"relativeTimeSeconds,omitempty"`
	PreparedBy          string `json:"preparedBy,omitempty"`
	WebsiteURL          string `json:"websiteUrl,omitempty"`
	Description         string `json:"description,omitempty"`
	Difficulty          int    `json:"difficulty,omitempty"`
	Kind                string `json:"kind,omitempty"`
	ICPCRegion          string `json:"icpcRegion,omitempty"`
	Country             string `json:"country,omitempty"`
	City                string `json:"city,omitempty"`
	Season              string `json:"season,omitempty"`
}

// Problem represents a Codeforces problem.
type Problem struct {
	ContestID int      `json:"contestId,omitempty"`
	ProblemsetName string `json:"problemsetName,omitempty"`
	Index     string   `json:"index"`
	Name      string   `json:"name"`
	Type      string   `json:"type"` // PROGRAMMING, QUESTION
	Points    float64  `json:"points,omitempty"`
	Rating    int      `json:"rating,omitempty"`
	Tags      []string `json:"tags"`
}

// Member represents a party member.
type Member struct {
	Handle string `json:"handle"`
	Name   string `json:"name,omitempty"`
}

// Party represents a contest participant (team or individual).
type Party struct {
	ContestID        int      `json:"contestId,omitempty"`
	Members          []Member `json:"members"`
	ParticipantType  string   `json:"participantType"` // CONTESTANT, PRACTICE, VIRTUAL, MANAGER, OUT_OF_COMPETITION
	TeamID           int      `json:"teamId,omitempty"`
	TeamName         string   `json:"teamName,omitempty"`
	Ghost            bool     `json:"ghost"`
	Room             int      `json:"room,omitempty"`
	StartTimeSeconds int64    `json:"startTimeSeconds,omitempty"`
}

// Submission represents a Codeforces submission.
type Submission struct {
	ID                  int     `json:"id"`
	ContestID           int     `json:"contestId,omitempty"`
	CreationTimeSeconds int64   `json:"creationTimeSeconds"`
	RelativeTimeSeconds int64   `json:"relativeTimeSeconds"`
	Problem             Problem `json:"problem"`
	Author              Party   `json:"author"`
	ProgrammingLanguage string  `json:"programmingLanguage"`
	Verdict             string  `json:"verdict,omitempty"` // OK, WRONG_ANSWER, TIME_LIMIT_EXCEEDED, etc.
	Testset             string  `json:"testset"`           // PRETESTS, TESTS, CHALLENGES, etc.
	PassedTestCount     int     `json:"passedTestCount"`
	TimeConsumedMillis  int64   `json:"timeConsumedMillis"`
	MemoryConsumedBytes int64   `json:"memoryConsumedBytes"`
	Points              float64 `json:"points,omitempty"`
}

// RatingChange represents a rating change after a contest.
type RatingChange struct {
	ContestID               int    `json:"contestId"`
	ContestName             string `json:"contestName"`
	Handle                  string `json:"handle"`
	Rank                    int    `json:"rank"`
	RatingUpdateTimeSeconds int64  `json:"ratingUpdateTimeSeconds"`
	OldRating               int    `json:"oldRating"`
	NewRating               int    `json:"newRating"`
}

// ProblemResult represents a result for a single problem in standings.
type ProblemResult struct {
	Points                    float64 `json:"points"`
	Penalty                   int     `json:"penalty,omitempty"`
	RejectedAttemptCount      int     `json:"rejectedAttemptCount"`
	Type                      string  `json:"type"` // PRELIMINARY, FINAL
	BestSubmissionTimeSeconds int64   `json:"bestSubmissionTimeSeconds,omitempty"`
}

// RanklistRow represents a row in the contest standings.
type RanklistRow struct {
	Party                  Party           `json:"party"`
	Rank                   int             `json:"rank"`
	Points                 float64         `json:"points"`
	Penalty                int             `json:"penalty"`
	SuccessfulHackCount    int             `json:"successfulHackCount"`
	UnsuccessfulHackCount  int             `json:"unsuccessfulHackCount"`
	ProblemResults         []ProblemResult `json:"problemResults"`
}

// Standings is the result of contest.standings.
type Standings struct {
	Contest  Contest       `json:"contest"`
	Problems []Problem    `json:"problems"`
	Rows     []RanklistRow `json:"rows"`
}

// RecentAction represents a recent action on Codeforces.
type RecentAction struct {
	TimeSeconds int64       `json:"timeSeconds"`
	BlogEntry   *BlogEntry  `json:"blogEntry,omitempty"`
	Comment     *Comment    `json:"comment,omitempty"`
}

// BlogEntry represents a blog post.
type BlogEntry struct {
	ID                int      `json:"id"`
	OriginalLocale    string   `json:"originalLocale"`
	CreationTimeSeconds int64  `json:"creationTimeSeconds"`
	AuthorHandle      string   `json:"authorHandle"`
	Title             string   `json:"title"`
	Content           string   `json:"content,omitempty"`
	Locale            string   `json:"locale"`
	ModificationTimeSeconds int64 `json:"modificationTimeSeconds"`
	AllowViewHistory  bool     `json:"allowViewHistory"`
	Tags              []string `json:"tags"`
	Rating            int      `json:"rating"`
}

// Comment represents a comment on a blog post.
type Comment struct {
	ID                  int    `json:"id"`
	CreationTimeSeconds int64  `json:"creationTimeSeconds"`
	CommentatorHandle   string `json:"commentatorHandle"`
	Locale              string `json:"locale"`
	Text                string `json:"text"`
	ParentCommentID     int    `json:"parentCommentId,omitempty"`
	Rating              int    `json:"rating"`
}
