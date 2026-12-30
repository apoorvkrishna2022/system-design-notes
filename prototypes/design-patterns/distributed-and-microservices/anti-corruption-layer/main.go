// Anti-corruption layer between a new lending service and a legacy CRM.
package main

import "fmt"

func crm() LegacyCRM {
	return LegacyCRM{
		"000001": "000001RAO,ASHA            A000125000+14031990",
		"000002": "000002DAS,RAVI            X000000500-01011985",
		"000003": "000003BAD,ROW             Q000000000+99999999",
	}
}

func main() {
	rec := crm()["000002"]
	fmt.Println("WITHOUT: business code slices raw records everywhere. Is this customer in credit?")
	fmt.Printf("   rec[27:36]=%q  (forgot the sign in rec[36]: a debt reads as money)\n", rec[27:36])

	fmt.Println("WITH an anti-corruption layer:")
	repo := LegacyAdapter{crm()}
	for _, id := range []string{"000001", "000002", "000003"} {
		ok, err := CanBorrow(repo, id)
		fmt.Printf("   %s canBorrow=%v err=%v\n", id, ok, err)
	}
	c, err := repo.Find("000001")
	fmt.Printf("   clean model: %s %s, balance %d, born %s, err=%v\n", c.FirstName, c.LastName, c.BalancePaise, c.Born.Format("2006-01-02"), err)
}
