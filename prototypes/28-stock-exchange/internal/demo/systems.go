package demo

import (
	"fmt"
	"path/filepath"
	"slices"

	"prototypes/28-stock-exchange/internal/domain"
	"prototypes/28-stock-exchange/internal/repository"
	"prototypes/28-stock-exchange/internal/service"
)

type coreView = *service.Core

func determinism(say printer, step func(string), dir string) error {
	step("4. Determinism: the log is the truth")
	path := filepath.Join(dir, "commands.mmap")
	log, err := repository.OpenMmapLog(path, 30_000)
	if err != nil {
		return err
	}
	cmds := Workload(20_000, 1)
	for _, c := range cmds {
		if err := log.Append(c); err != nil {
			return err
		}
	}
	live := NewCore(repository.NewLinkedBook)
	if err := Replay(live, cmds); err != nil {
		return err
	}
	if err := log.Close(); err != nil { // "the process dies"
		return err
	}
	log, err = repository.OpenMmapLog(path, 30_000)
	if err != nil {
		return err
	}
	recovered := NewCore(repository.NewLinkedBook)
	if err := Replay(recovered, log.From(1)); err != nil {
		return err
	}
	say("  replayed %d commands from the memory-mapped log: state %016x vs live %016x, equal: %v",
		len(log.From(1)), recovered.Hash(), live.Hash(), recovered.Hash() == live.Hash())
	swapped := slices.Clone(cmds)
	for i := 100; i+1 < len(swapped); i += 100 {
		swapped[i], swapped[i+1] = swapped[i+1], swapped[i]
	}
	other := NewCore(repository.NewLinkedBook)
	if err := Replay(other, swapped); err != nil {
		return err
	}
	say("  same commands, 1%% of neighbours swapped (no sequencer): equal: %v", other.Hash() == live.Hash())
	_, err = recovered.Apply(domain.Command{Seq: recovered.Applied() + 2})
	say("  a gap in the input is refused: %v", err)
	return log.Close()
}

func failover(say printer, step func(string), _ string) error {
	step("5. Hot-warm failover with exactly-once output")
	cmds := Workload(3000, 5)
	log := &repository.MemoryLog{}
	for _, c := range cmds {
		if err := log.Append(c); err != nil {
			return err
		}
	}
	gate := &service.Gate{}
	primary := &service.Replica{Name: "primary", Core: NewCore(repository.NewLinkedBook), Leader: true, Epoch: 1}
	warm := &service.Replica{Name: "warm", Core: NewCore(repository.NewLinkedBook)}
	all := log.From(1)
	if err := primary.Consume(all[:2000], gate); err != nil {
		return err
	}
	if err := warm.Consume(all[:2000], gate); err != nil {
		return err
	}
	// The primary applies 50 more commands but dies before publishing them.
	primary.Leader = false
	if err := primary.Consume(all[2000:2050], gate); err != nil {
		return err
	}
	primary.Leader = true // it still believes it leads
	if err := warm.Consume(all[2000:2050], gate); err != nil {
		return err
	}
	say("  published %d events, then the primary stalls with output unsent", gate.LastSeq)
	mon := &service.Monitor{MaxMissed: 3}
	for tick := 1; ; tick++ {
		say("    heartbeat %d missed", tick)
		if mon.Tick(false) {
			break
		}
	}
	warm.Promote(2, gate)
	say("  warm promoted (epoch 2) and resent the gap: now %d events", gate.LastSeq)
	if err := warm.Consume(all[2050:], gate); err != nil {
		return err
	}
	stale := gate.Send(primary.Epoch, []domain.Event{{Seq: gate.LastSeq + 1}})
	say("  old primary wakes and tries to publish with epoch 1: accepted=%v", stale)

	ref := &service.Gate{}
	single := &service.Replica{Core: NewCore(repository.NewLinkedBook), Leader: true}
	if err := single.Consume(all, ref); err != nil {
		return err
	}
	say("  clients saw %d events; a run with no failure produces %d; identical: %v",
		len(gate.Sent), len(ref.Sent), slices.Equal(gate.Sent, ref.Sent))
	if !slices.Equal(gate.Sent, ref.Sent) {
		return fmt.Errorf("failover lost or duplicated output")
	}
	return nil
}
