package seed

import (
	"encoding/json"
	"fmt"

	"github.com/mrmikosu/bewerber-portal/go-mappe/internal/auth"
	"github.com/mrmikosu/bewerber-portal/go-mappe/internal/db"
	"github.com/mrmikosu/bewerber-portal/go-mappe/internal/models"
)

const (
	Email    = "bewerbung@wollgramm.de"
	Password = "Wollgramm2026!"
	Name     = "Michael Wollgramm"
)

var skills = []string{
	"Eventmanagement",
	"Projektsteuerung",
	"Veranstaltungsorganisation",
	"Budget- & Ressourcenplanung",
	"Personal- & Einsatzplanung",
	"Stakeholder-Kommunikation",
	"Marketing & Kommunikation",
	"Gastronomie- & Eventkonzepte",
	"Ablauf- & Qualitätskontrolle",
	"Teamführung",
	"Veranstaltungstechnik",
	"Englisch (gute Kenntnisse)",
}

type careerSpec struct {
	Kind, Title, Org, Start, End, Desc string
	Sort                               int
}

var careers = []careerSpec{
	{"job", "Mitgründer & Geschäftsführer – Event- und Projektleitung", "Wollgramm & Wild GbR", "2006-03", "2026-01",
		"Unternehmensgründung und operative Leitung eines Veranstaltungsservice. Verantwortung für Konzeption, Planung, Budget und Durchführung von Events; Aufbau von Gastronomie- und Eventkonzepten; Personal- und Einsatzplanung, Mitarbeiterführung, Marketing sowie Kunden- und Stakeholderkommunikation. Formate u. a. Cocktailbar zur FIFA-WM 2006 am Potsdamer Platz und Betrieb der „Woanders Bar“. Nach Beendigung Anfang 2026 Fokus auf Event- und Projektmanagement.", 0},
	{"job", "Pädagogischer Mitarbeiter im Nachtdienst – Haus der MILAA / Clearingstelle", "MILAA gGmbH", "2022-07", "2024-12",
		"Verantwortung im Schichtbetrieb einer Clearingstelle: strukturierte Abläufe, Teamabstimmung und zuverlässige Betreuung in einem sensiblen Umfeld – stärkt Organisationsvermögen, Belastungstauglichkeit und klare Kommunikation.", 1},
	{"job", "Digitale Projektwerkzeuge für Planung, Licht & Audio", "Eigenprojekte / Digitale Werkzeuge", "2020-01", "heute",
		"Eigenständige Projektarbeit von Anforderung bis Umsetzung: digitale Tools für Lichtsteuerung (DMX/WLED), Audio-/DSP-Workflows und kollaborative Werkstattprozesse. Zeigt strukturiertes Projektvorgehen, technische Affinität und die Fähigkeit, Tools für Event- und Produktionskontexte nutzbar zu machen.", 2},
	{"job", "Game & Facility Support – Event- und Locationsbetrieb", "PENG COMMUNICATIONS", "2017-11", "2018-05",
		"Unterstützung im laufenden Betrieb einer kommunikations- und eventnahen Location: Facility- und Gästeprozesse, reibungslose Abläufe vor Ort und schnelle Problemlösung im Live-Betrieb.", 3},
	{"job", "Betriebsleitung – Cocktailbar mit Kleinkunst- und Musikprogramm", "Woanders Bar", "2012-11", "2015-12",
		"Operative Leitung einer Veranstaltungsstätte: Programmplanung und Durchführung von Musik- und Kleinkunstformaten, Gastronomieprozesse, Personal- und Schichtplanung, Gästekommunikation und Qualitätssicherung im laufenden Betrieb.", 4},
	{"job", "Freiberuflicher Barkeeper", "Krazy Town", "2011-05", "2011-09",
		"Service und Bar-Betrieb in hochfrequentierten Situationen – Gästeorientierung, Tempo und Teamabstimmung unter Live-Bedingungen.", 5},
	{"job", "Freiberufliche Lehr- und Projekttätigkeit", "Senat von Berlin / Löwenzahn-Grundschule", "2008-01", "2010-07",
		"Eigenverantwortliche Schulprojekte und Lehrtätigkeit auf Honorarbasis: Zielklärung, Vorbereitung, Durchführung und Nachbereitung mit klaren Zeit- und Abstimmungsrahmen.", 6},
	{"education", "Diplom-Betriebswirt (FH) – Betriebswirtschaftslehre (Fernstudium)", "Technische Fachhochschule Wildau", "2001-09", "2008-05",
		"Schwerpunkte Marketing, Rechnungswesen/Controlling/Steuern und Personalmanagement – belastbare Basis für Budgetverantwortung, Kalkulation und Personaleinsatz im Event- und Projektumfeld. Abschluss: Mai 2008.", 7},
	{"job", "Schulhelfer", "Tandem BQG", "2002-08", "2009-07",
		"Unterstützung von Lehrkräften bei der Begleitung von Schülerinnen und Schülern mit Behinderungen – verlässliche Teamarbeit, Empathie und strukturierte Tagesabläufe.", 8},
	{"job", "Callcenter Agent", "Emnid Institut für Markt- und Meinungsforschung", "2001-06", "2002-08",
		"Telefonische Befragungen und Marktforschung: strukturierte Gesprächsführung, Zielerreichung und Auswertung unter Zeitvorgaben.", 9},
	{"education", "Fachhochschulreife", "Sala-Kochmann-Schule für Sozialpädagogik", "1998-08", "2000-07",
		"Abschluss Fachhochschulreife, Juli 2000.", 10},
}

func Run(store *db.Store) error {
	hash, err := auth.HashPassword(Password)
	if err != nil {
		return err
	}
	u, err := store.UserByEmail(Email)
	if err != nil {
		return err
	}
	if u == nil {
		u, err = store.CreateUser(Email, hash, Name)
		if err != nil {
			return err
		}
	} else if err := store.UpdatePassword(u.ID, hash); err != nil {
		return err
	}

	p, err := store.ProfileByUserID(u.ID)
	if err != nil || p == nil {
		return fmt.Errorf("profile missing")
	}
	skillsJSON, _ := json.Marshal(skills)
	p.FirstName = "Michael"
	p.LastName = "Wollgramm"
	p.Headline = "Event- & Projektmanager | Veranstaltungsorganisation & Steuerung"
	p.ClaimQuote = "Von der Idee bis zur Durchführung – Events und Projekte, die greifen."
	p.ShortBio = `Event- und Projektmanager mit Diplom-Betriebswirt (FH) und rund 20 Jahren Praxis in Veranstaltungsorganisation, Gastronomiekonzepten und unternehmerischer Projektsteuerung.

Als Mitgründer und Geschäftsführer der Wollgramm & Wild GbR habe ich Formate von der Konzeption über Budget, Personal und Marketing bis zur Live-Durchführung verantwortet – darunter Großevents (u. a. Cocktailbar zur FIFA-WM 2006 am Potsdamer Platz) und der Betrieb der „Woanders Bar“ mit laufendem Programm.

Stärken: End-to-End-Projektsteuerung, Stakeholder- und Kundenkommunikation, Personal- und Einsatzplanung, Ablauf- und Qualitätskontrolle sowie die Verbindung von Organisation, Kreativität und Technik. Ergänzend: Erfahrung in pädagogischer Teamarbeit und digitalen Werkzeugen für Planung und Umsetzung.

Nach Beendigung der GbR Anfang 2026 gezielt auf Positionen im Event- und Projektmanagement ausgerichtet.`
	p.MiniBio = "Event- und Projektmanager mit 20 Jahren Praxis: Konzeption, Personal, Budget und Durchführung – von Großformaten bis zum laufenden Veranstaltungsbetrieb."
	p.Phone = "030-66623236"
	p.Street = "Krokusstrasse 86"
	p.PostalCode = "12357"
	p.City = "Berlin"
	p.Country = "Deutschland"
	p.SkillsJSON = string(skillsJSON)
	if err := store.SaveProfile(p); err != nil {
		return err
	}

	if _, err := store.DB.Exec(`DELETE FROM career_entries WHERE profile_id = ?`, p.ID); err != nil {
		return err
	}
	for _, c := range careers {
		entry := &models.CareerEntry{
			ProfileID: p.ID, Kind: c.Kind, Title: c.Title, Org: c.Org,
			StartDate: c.Start, EndDate: c.End, Description: c.Desc, SortOrder: c.Sort,
		}
		if err := store.AddCareer(entry); err != nil {
			return err
		}
	}

	_, _ = store.DB.Exec(`UPDATE users SET is_admin = 1 WHERE id = ?`, u.ID)

	if _, err := store.DB.Exec(`DELETE FROM references_entries WHERE profile_id = ?`, p.ID); err != nil {
		return err
	}
	_ = store.AddReference(&models.Reference{
		ProfileID: p.ID, Name: "Beispiel-Referenz", Role: "Geschäftsführung · Eventpartner",
		URL: "https://wollgramm.de", SortOrder: 0,
	})

	fmt.Printf("Seeded full profile for %s / %s (%d careers)\n", Email, Password, len(careers))
	return nil
}
