package analysis

import (
	"math"
)

type InputMatch struct {
	Kills       int
	Deaths      int
	Assists     int
	CS          int
	VisionScore int
	Damage      int
	Duration    int // Seconds
	Win         bool
}

type Result struct {
	OverallScore float64
	Radar        RadarData
	Categories   []Category
}

type RadarData struct {
	Combat     float64
	Vision     float64
	Farming    float64
	Objectives float64
	Survival   float64
}

type Category struct {
	Name  string
	Score float64
	Grade string
	Tips  []string
}

// Analyze processes a list of matches and returns the performance analysis.
func Analyze(matches []InputMatch) Result {
	if len(matches) == 0 {
		return Result{}
	}

	var totalCombat, totalVision, totalFarming, totalSurvival float64
	var count float64

	for _, m := range matches {
		durationMin := float64(m.Duration) / 60.0
		if durationMin == 0 {
			durationMin = 1
		}

		// 1. Farming Score (CS/min)
		csPerMin := float64(m.CS) / durationMin
		// Target: 8.0/min -> 100 pts
		farmScore := math.Min(100, (csPerMin/8.0)*100)
		totalFarming += farmScore

		// 2. Vision Score (Vision/min)
		visionPerMin := float64(m.VisionScore) / durationMin
		// Target: 1.5/min -> 100 pts (Support needs more, but avg for MVP)
		visionScore := math.Min(100, (visionPerMin/1.5)*100)
		totalVision += visionScore

		// 3. Combat Score (KDA + Dmg)
		kda := calculateKDA(m.Kills, m.Deaths, m.Assists)
		// Target KDA: 4.0 -> 100
		combatScore := math.Min(100, (kda/4.0)*100)
		totalCombat += combatScore

		// 4. Survival Score (Deaths per game)
		// Target: < 3 deaths -> 100. > 10 deaths -> 0.
		// Logic: 100 - (Deaths * 10) ? No.
		// If 0 deaths -> 100. 10 deaths -> 0.
		deathScore := math.Max(0, 100-(float64(m.Deaths)*10))
		totalSurvival += deathScore

		count++
	}

	radar := RadarData{
		Combat:     totalCombat / count,
		Vision:     totalVision / count,
		Farming:    totalFarming / count,
		Survival:   totalSurvival / count,
		Objectives: 75.0, // Hardcoded for MVP as we don't have Objective data in Input yet
	}

	overall := (radar.Combat + radar.Vision + radar.Farming + radar.Survival + radar.Objectives) / 5

	return Result{
		OverallScore: math.Round(overall*10) / 10,
		Radar:        radar,
		Categories: []Category{
			{Name: "Combat", Score: math.Round(radar.Combat), Grade: getGrade(radar.Combat), Tips: []string{"Fight better!"}},
			{Name: "Vision", Score: math.Round(radar.Vision), Grade: getGrade(radar.Vision), Tips: []string{"Place more wards."}},
			{Name: "Farming", Score: math.Round(radar.Farming), Grade: getGrade(radar.Farming), Tips: []string{"Practice last hitting."}},
			{Name: "Survival", Score: math.Round(radar.Survival), Grade: getGrade(radar.Survival), Tips: []string{"Don't feed."}},
		},
	}
}

func calculateKDA(k, d, a int) float64 {
	if d == 0 {
		return float64(k + a)
	}
	return float64(k+a) / float64(d)
}

func getGrade(score float64) string {
	if score >= 90 {
		return "S"
	}
	if score >= 80 {
		return "A"
	}
	if score >= 70 {
		return "B"
	}
	if score >= 50 {
		return "C"
	}
	return "D"
}
