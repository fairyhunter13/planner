package plan

type Profile struct {
	Name                 string   `json:"name"`
	Age                  int      `json:"age"`
	Goal                 string   `json:"goal"`
	WeeklyHours          float64  `json:"weeklyHours"`
	CurrentWeeklyMinutes int      `json:"currentWeeklyMinutes"`
	Injuries             []string `json:"injuries"`
}

// Day is 1 (Monday) to 7 (Sunday). Intensity is easy, moderate, hard or rest.
type Session struct {
	Week      int    `json:"week"`
	Day       int    `json:"day"`
	Type      string `json:"type"`
	Minutes   int    `json:"minutes"`
	Intensity string `json:"intensity"`
	Notes     string `json:"notes"`
}

type Plan struct {
	Sessions []Session `json:"sessions"`
}

type Violation struct {
	Rule    string `json:"rule"`
	Week    int    `json:"week"`
	Message string `json:"message"`
}

const Weeks = 4

// WeeklyMinutes indexes 1..Weeks; index 0 is unused.
func (p Plan) WeeklyMinutes() [Weeks + 1]int {
	var out [Weeks + 1]int
	for _, s := range p.Sessions {
		if s.Week >= 1 && s.Week <= Weeks {
			out[s.Week] += s.Minutes
		}
	}
	return out
}
