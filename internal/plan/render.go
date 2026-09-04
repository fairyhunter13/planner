package plan

import (
	_ "embed"
	"html/template"
	"io"
	"sort"
	"time"
)

//go:embed plan.html
var pageSrc string

var page = template.Must(template.New("plan").Funcs(template.FuncMap{
	"dayName": dayName,
}).Parse(pageSrc))

var dayNames = [8]string{"", "Monday", "Tuesday", "Wednesday", "Thursday", "Friday", "Saturday", "Sunday"}

func dayName(d int) string {
	if d < 1 || d > 7 {
		return "?"
	}
	return dayNames[d]
}

type weekView struct {
	Number   int
	Minutes  int
	Sessions []Session
}

type pageView struct {
	Profile   Profile
	Weeks     []weekView
	Generated string
	Repairs   int
}

// Render writes the published page. It renders only a validated plan: publish is the third
// pipeline step and it must never emit something the gate rejected.
func Render(w io.Writer, pr Profile, p Plan, repairs int) error {
	mins := p.WeeklyMinutes()
	var weeks []weekView
	for n := 1; n <= Weeks; n++ {
		var ss []Session
		for _, s := range p.Sessions {
			if s.Week == n {
				ss = append(ss, s)
			}
		}
		sort.Slice(ss, func(i, j int) bool { return ss[i].Day < ss[j].Day })
		weeks = append(weeks, weekView{Number: n, Minutes: mins[n], Sessions: ss})
	}
	return page.Execute(w, pageView{
		Profile:   pr,
		Weeks:     weeks,
		Generated: time.Now().UTC().Format("2006-01-02 15:04 UTC"),
		Repairs:   repairs,
	})
}
