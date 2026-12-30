// Demo of the Repository pattern on a subscription-billing job.
package main

import (
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"prototypes/design-patterns/data-access-and-enterprise/repository/internal/domain"
	"prototypes/design-patterns/data-access-and-enterprise/repository/internal/repository"
	"prototypes/design-patterns/data-access-and-enterprise/repository/internal/service"
)

// renewNaive knows the storage format ("cents|unixtime|status"), so every
// function like it must change when the format does.
func renewNaive(table map[string]string, now time.Time) (charged int) {
	for _, row := range table {
		col := strings.Split(row, "|")
		at, err := strconv.ParseInt(col[1], 10, 64)
		if err == nil && col[2] == "active" && at <= now.Unix() {
			charged++
		}
	}
	return charged
}

func main() {
	now := time.Date(2030, 1, 15, 0, 0, 0, 0, time.UTC)

	fmt.Println("WITHOUT: business code parses raw rows")
	table := map[string]string{"s1": fmt.Sprintf("999|%d|active", now.Unix())}
	fmt.Printf("  old format: %d due\n", renewNaive(table, now))
	table["s1"] = fmt.Sprintf("999|USD|%d|active", now.Unix()) // a DBA adds a currency column
	fmt.Printf("  after adding one column: %d due (revenue silently lost)\n", renewNaive(table, now))

	fmt.Println("WITH: the service asks a repository for what is DueBy(now)")
	dir, err := os.MkdirTemp("", "repo-demo")
	if err != nil {
		log.Fatal(err)
	}
	defer os.RemoveAll(dir)
	file, err := repository.OpenFile(filepath.Join(dir, "subs.json"))
	if err != nil {
		log.Fatal(err)
	}
	charge := func(customer string, _ int64) error {
		if customer == "bo" {
			return errors.New("card declined")
		}
		return nil
	}
	for _, repo := range []repository.Subscriptions{repository.NewMemory(), file} {
		name := fmt.Sprintf("%T", repo)
		for _, c := range []string{"ada", "bo", "cy"} {
			if err := repo.Save(domain.Subscription{ID: "sub-" + c, Customer: c, Cents: 999, RenewsAt: now, Status: domain.Active}); err != nil {
				log.Fatal(err)
			}
		}
		ok, failed, err := service.NewBilling(repo, charge).Renew(now)
		if err != nil {
			log.Fatal(err)
		}
		bo, err := repo.Get("sub-bo")
		if err != nil {
			log.Fatal(err)
		}
		fmt.Printf("  %-19s renewed=%d declined=%d bo.status=%s\n", name, ok, failed, bo.Status)
	}
}
