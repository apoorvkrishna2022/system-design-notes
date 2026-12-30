// Demo of DAO: the device-token table of a notification service.
package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// notify is business code: it only knows the DAO interface. invalid holds the
// tokens the push provider rejected, which must be pruned.
func notify(dao DeviceTokenDAO, user string, invalid map[string]bool) (sent, pruned int, err error) {
	tokens, err := dao.ListByUser(user)
	if err != nil {
		return 0, 0, err
	}
	for _, t := range tokens {
		if invalid[t.Value] {
			if err := dao.Delete(t.Value); err != nil {
				return sent, pruned, err
			}
			pruned++
			continue
		}
		sent++
	}
	return sent, pruned, nil
}

func main() {
	fmt.Println("WITHOUT: the sender splits the file format itself")
	line := `"tok,1",ada,ios` // a legal CSV row whose token contains a comma
	col := strings.Split(line, ",")
	fmt.Printf("  parsed user=%q platform=%q (wrong: the user is ada)\n", col[1], col[2])

	fmt.Println("WITH: the sender calls the DAO")
	dir, err := os.MkdirTemp("", "dao-demo")
	if err != nil {
		panic(err)
	}
	defer os.RemoveAll(dir)
	path := filepath.Join(dir, "tokens.csv")
	file, err := OpenCSVDAO(path)
	if err != nil {
		panic(err)
	}
	for _, dao := range []DeviceTokenDAO{NewMemoryDAO(), file} {
		for _, t := range []Token{{"tok,1", "ada", "ios"}, {"tok2", "ada", "android"}, {"tok3", "bo", "ios"}} {
			if err := dao.Upsert(t); err != nil {
				panic(err)
			}
		}
		sent, pruned, err := notify(dao, "ada", map[string]bool{"tok2": true})
		fmt.Printf("  %-15T sent=%d pruned=%d err=%v\n", dao, sent, pruned, err)
	}
	again, err := OpenCSVDAO(path)
	if err != nil {
		panic(err)
	}
	left, _ := again.ListByUser("ada")
	fmt.Println("  after restart ada has:", left)
}
