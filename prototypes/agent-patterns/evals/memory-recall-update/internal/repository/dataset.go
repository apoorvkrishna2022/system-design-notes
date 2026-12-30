package repository

import "prototypes/agent-patterns/evals/memory-recall-update/internal/domain"

func set(subject, attr, value string) domain.Op {
	return domain.Op{Key: domain.Key{Subject: subject, Attribute: attr}, Value: value}
}

func key(subject, attr string) domain.Key { return domain.Key{Subject: subject, Attribute: attr} }

// Sessions is the conversation history, with the gold memory operations.
func Sessions() []domain.Session {
	return []domain.Session{
		{ID: 1, Text: "I'm Ana. I live in Pune and my dog is called Biscuit.", Gold: []domain.Op{set("ana", "city", "Pune"), set("ana", "dog", "Biscuit")}},
		{ID: 2, Text: "I work at a bakery. My phone number is 555-0100. Lovely weather today.", Gold: []domain.Op{set("ana", "job", "baker"), set("ana", "phone", "555-0100")}},
		{ID: 3, Text: "Big news: I moved to Lisbon.", Gold: []domain.Op{set("ana", "city", "Lisbon")}},
		{ID: 4, Text: "I changed jobs, I teach now. Please forget my phone number.", Gold: []domain.Op{set("ana", "job", "teacher"), {Key: key("ana", "phone"), Forget: true}}},
	}
}

// Questions probes each memory ability separately.
func Questions() []domain.Question {
	q := func(cat, text, want string, outdated []string, keys ...domain.Key) domain.Question {
		return domain.Question{Category: cat, Text: text, Want: want, Outdated: outdated, Keys: keys}
	}
	before := q(domain.Temporal, "Which city did Ana live in before the current one?", "Pune", nil, key("ana", "city"))
	before.Previous = true
	return []domain.Question{
		q(domain.Extraction, "What is Ana's dog called?", "Biscuit", nil, key("ana", "dog")),
		q(domain.MultiSession, "Give Ana's dog and current job.", "Biscuit, teacher", []string{"baker"}, key("ana", "dog"), key("ana", "job")),
		q(domain.Update, "Where does Ana live?", "Lisbon", []string{"Pune"}, key("ana", "city")),
		q(domain.Update, "What is Ana's job?", "teacher", []string{"baker"}, key("ana", "job")),
		before,
		q(domain.Abstention, "What is Ana's sister called?", domain.Unknown, nil, key("ana", "sister")),
		q(domain.Forgetting, "What is Ana's phone number?", domain.Unknown, []string{"555-0100"}, key("ana", "phone")),
	}
}
