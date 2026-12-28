package model

// theLastLightLegal: The Last Light, the Godot action RPG. The game has no networking code, no account,
// no analytics SDK, no ads and no purchases inside it, so the App Store privacy label is "Data Not
// Collected"; keep this policy in step with that label.
func theLastLightLegal() LegalApp {
	const (
		operator = "Fernando Correia (FC Software Studio)"
		contact  = "fernando@facorreia.com"
		updated  = "24 December 2026"
	)
	app := LegalApp{
		Slug:          "the-last-light",
		Name:          "The Last Light",
		Operator:      operator,
		SupportEmail:  contact,
		PrivacyEmail:  contact,
		WebsiteURL:    "https://facorreia.com/projects/the-last-light",
		SupportIntro:  "Email is the fastest route. Tell us your device and system version, the hero you were playing, the level, and what happened. A screenshot or a short screen recording helps a lot.",
		DeleteHeading: "Delete your data",
		DeleteBody:    "The Last Light has no account: your progress, best times and settings live only on your device. Deleting the game deletes all of it.",
	}
	app.Privacy = LegalDocument{
		AppName: "The Last Light", Kind: "privacy",
		Title:       "The Last Light Privacy Policy",
		LastUpdated: updated,
		Intro:       "The Last Light is a single-player action game operated by " + operator + ". It works without an account, and we do not collect personal data.",
		Sections: []LegalSection{
			{Heading: "What stays on your device", Body: []string{
				"Your progress with each hero, your best times and your settings are stored only on your device. We have no copy and no server that receives them.",
				"If you back up your device, for example with iCloud, that backup can include the game's saved data. The backup is between you and the company that provides it.",
			}},
			{Heading: "What we do not do", Body: []string{
				"The game never connects to the internet. It has no analytics or advertising SDKs, no ads and no purchases inside it. It does not track you, does not use your camera, microphone, photos or location, and does not sell or share data.",
				"If you share crash reports and app analytics with developers in your device's settings, the store you installed the game from may provide us anonymous, aggregated crash and usage statistics. You control that in your device's settings.",
			}},
			{Heading: "Test versions", Body: []string{
				"If you play a test version through Apple's TestFlight, Apple shares crash reports, usage information and any feedback you choose to send with us. Apple's own privacy policy applies to TestFlight.",
			}},
			{Heading: "When you write to us", Body: []string{
				"If you email us, we use your address and message only to answer you.",
			}},
			{Heading: "Children", Body: []string{
				"The Last Light does not knowingly collect personal data from anyone, including children.",
			}},
			{Heading: "Deleting your data", Body: []string{
				"Deleting the game removes everything it stored on the device. There is nothing to delete on our side, except emails you sent us, which we delete if you ask.",
			}},
			{Heading: "Your rights and contact", Body: []string{
				"Under the GDPR you may contact us about any privacy question at " + contact + ". You can also complain to your national data-protection authority (in Portugal, the CNPD).",
				"If this policy changes, the date above changes, and the store's privacy label is updated before that version ships.",
			}},
		},
	}
	app.Terms = LegalDocument{
		AppName: "The Last Light", Kind: "terms",
		Title:       "The Last Light Terms of Use",
		LastUpdated: updated,
		Intro:       "These Terms govern your use of The Last Light (the \"Game\"), operated by " + operator + ". By downloading or playing the Game you agree to them.",
		Sections: []LegalSection{
			{Heading: "Licence", Body: []string{
				"We grant you a personal, non-transferable, revocable licence to play the Game on devices you own or control, in accordance with the terms of the store you got it from (for the App Store, the Apple Media Services Terms) and these Terms.",
			}},
			{Heading: "Recording and streaming", Body: []string{
				"You may record, stream and share videos and screenshots of the Game, including on channels that earn money.",
			}},
			{Heading: "Acceptable use", Body: []string{
				"Do not resell or redistribute the Game, or use its art, music, story or characters in another product without our written permission.",
			}},
			{Heading: "Saved progress", Body: []string{
				"Your progress is stored only on your device. We cannot restore it if the Game is deleted or the device is lost.",
			}},
			{Heading: "Flashing effects", Body: []string{
				"The Game contains bright effects and screen flashes. Stop playing and seek medical advice if you feel unwell.",
			}},
			{Heading: "Disclaimer and liability", Body: []string{
				"The Game is provided \"as is\" without warranties of any kind. To the maximum extent permitted by law, " + operator + " is not liable for indirect or consequential damages arising from its use. Nothing limits liability that cannot be excluded by law, or your statutory rights as a consumer.",
			}},
			{Heading: "Changes", Body: []string{
				"We may update these Terms; the date above changes when we do, and continued use after a change means you accept it.",
			}},
			{Heading: "Governing law", Body: []string{
				"These Terms are governed by the laws of Portugal, without regard to conflict-of-laws rules. Consumers in the EU keep the protections of their country of residence.",
			}},
			{Heading: "Contact", Body: []string{"Questions about these Terms: " + contact + "."}},
		},
	}
	return app
}
