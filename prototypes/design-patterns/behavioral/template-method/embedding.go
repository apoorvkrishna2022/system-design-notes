package main

// This file shows the trap for people coming from Java or C++: embedding is
// NOT inheritance. A method of the embedded type cannot call an "override".

type baseReport struct{}

func (baseReport) Title() string    { return "generic report" }
func (b baseReport) Render() string { return "== " + b.Title() + " ==" } // always baseReport.Title

type salesReport struct{ baseReport }

func (salesReport) Title() string { return "sales report" } // shadows, does not override
