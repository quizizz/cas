package main

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"hash/fnv"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/quizizz/cas"
	"github.com/quizizz/cas/grading"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type config struct {
	uri      string
	database string
	out      string
	shards   int
	shard    int
	limit    int
	timeout  time.Duration
	maxLen   int
	maxTime  time.Duration
	float    string
	sample   int
	only     string
}

type typeStats struct {
	Responses        int64
	ResultMatch      int64
	FullMatch        int64
	Groups           int64
	GroupResultMatch int64
	GroupFullMatch   int64
	Confusion        map[string]int64
	ErrorPairs       map[string]int64
}

type stats struct {
	Questions int64
	ByType    map[string]*typeStats
}

type checkpoint struct {
	LastID         string
	Stats          stats
	MismatchOffset int64
	SampleOffset   int64
	Done           bool
	Seconds        float64
}

type stored struct {
	result string
	err    string
	hasErr bool
}

type group struct {
	count   bson.RawValue
	answer  bson.RawValue
	meta    bson.RawValue
	sample  primitive.ObjectID
	stored  map[stored]int64
	ordinal int
}

type record struct {
	Question string `json:"q"`
	Type     string `json:"t"`
	Sample   string `json:"sample"`
	Seed     uint32 `json:"seed"`
	Count    int64  `json:"n,omitempty"`
	Stored   *side  `json:"stored,omitempty"`
	Go       side   `json:"go"`
	Answer   string `json:"answer,omitempty"`
	Expected string `json:"expected,omitempty"`
}

type side struct {
	Result string  `json:"r"`
	Error  *string `json:"e"`
}

func mulberry32(state uint32) func() float64 {
	return func() float64 {
		state += 0x6D2B79F5
		t := (state ^ (state >> 15)) * (1 | state)
		t = (t + (t^(t>>7))*(61|t)) ^ t
		return float64(t^(t>>14)) / 4294967296
	}
}

func hashText(text string) uint32 {
	hasher := fnv.New32a()
	hasher.Write([]byte(text))
	return hasher.Sum32()
}

func copyValue(value bson.RawValue) bson.RawValue {
	return bson.RawValue{Type: value.Type, Value: append([]byte(nil), value.Value...)}
}

func keyPart(value bson.RawValue) string {
	return string([]byte{byte(value.Type)}) + string(value.Value)
}

func newTypeStats() *typeStats {
	return &typeStats{Confusion: map[string]int64{}, ErrorPairs: map[string]int64{}}
}

func (s *stats) forType(name string) *typeStats {
	if s.ByType == nil {
		s.ByType = map[string]*typeStats{}
	}
	if s.ByType[name] == nil {
		s.ByType[name] = newTypeStats()
	}
	return s.ByType[name]
}

func clip(text string, limit int) string {
	runes := []rune(text)
	if len(runes) <= limit {
		return text
	}
	return string(runes[:limit]) + "…"
}

func describeError(has bool, text string) string {
	if !has {
		return "-"
	}
	return clip(text, 90)
}

type runner struct {
	cfg        config
	questions  *mongo.Collection
	responses  *mongo.Collection
	state      checkpoint
	mismatches *os.File
	samples    *os.File
	poison     map[string]bool
	evaluator  grading.Evaluator
	current    atomic.Value
	started    time.Time
}

type inFlight struct {
	key   string
	since time.Time
}

func (r *runner) path(name string) string {
	return filepath.Join(r.cfg.out, fmt.Sprintf("shard%02d.%s", r.cfg.shard, name))
}

func (r *runner) loadCheckpoint() {
	data, err := os.ReadFile(r.path("checkpoint.json"))
	if err != nil {
		return
	}
	if err := json.Unmarshal(data, &r.state); err != nil {
		fatal("bad checkpoint: %v", err)
	}
}

func (r *runner) saveCheckpoint() {
	r.mismatches.Sync()
	r.samples.Sync()
	offset, _ := r.mismatches.Seek(0, 1)
	sampleOffset, _ := r.samples.Seek(0, 1)
	r.state.MismatchOffset = offset
	r.state.SampleOffset = sampleOffset
	r.state.Seconds = time.Since(r.started).Seconds()
	data, _ := json.Marshal(r.state)
	temp := r.path("checkpoint.tmp")
	if err := os.WriteFile(temp, data, 0o644); err != nil {
		fatal("checkpoint: %v", err)
	}
	if err := os.Rename(temp, r.path("checkpoint.json")); err != nil {
		fatal("checkpoint: %v", err)
	}
}

func fatal(format string, args ...interface{}) {
	fmt.Fprintf(os.Stderr, format+"\n", args...)
	os.Exit(1)
}

func openAt(path string, offset int64) *os.File {
	file, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0o644)
	if err != nil {
		fatal("open %s: %v", path, err)
	}
	if err := file.Truncate(offset); err != nil {
		fatal("truncate %s: %v", path, err)
	}
	if _, err := file.Seek(offset, 0); err != nil {
		fatal("seek %s: %v", path, err)
	}
	return file
}

func (r *runner) loadPoison() {
	r.poison = map[string]bool{}
	data, err := os.ReadFile(r.path("poison.txt"))
	if err != nil {
		return
	}
	for _, line := range strings.Split(string(data), "\n") {
		if line != "" {
			r.poison[line] = true
		}
	}
}

func (r *runner) watchdog() {
	for {
		time.Sleep(250 * time.Millisecond)
		flight, _ := r.current.Load().(inFlight)
		if flight.key == "" || time.Since(flight.since) < r.cfg.timeout {
			continue
		}
		file, err := os.OpenFile(r.path("poison.txt"), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
		if err == nil {
			file.WriteString(flight.key + "\n")
			file.Close()
		}
		fmt.Printf("timeout on %s, restarting\n", flight.key)
		os.Exit(3)
	}
}

func evaluatorOf(cfg config) grading.Evaluator {
	switch cfg.float {
	case "native":
		cas.SetFloatModel(cas.FloatModelNative)
	case "fused":
		cas.SetFloatModel(cas.FloatModelFused)
	case "unfused":
		cas.SetFloatModel(cas.FloatModelUnfused)
	default:
		fatal("unknown float model %q", cfg.float)
	}
	return grading.Evaluator{MaxInputLength: cfg.maxLen, TimeLimit: cfg.maxTime}
}

func shardOf(id string, shards int) int {
	return int(hashText(id) % uint32(shards))
}

func storedOf(document bson.Raw) stored {
	value := stored{}
	if result, ok := document.Lookup("kasResult").StringValueOK(); ok {
		value.result = result
	}
	if text, ok := document.Lookup("kasError").StringValueOK(); ok {
		value.err = text
		value.hasErr = true
	}
	return value
}

func summarize(value bson.RawValue) string {
	if text, ok := value.StringValueOK(); ok {
		return clip(text, 300)
	}
	return clip(value.String(), 300)
}

func (r *runner) loadGroups(ctx context.Context, questionID string) []*group {
	projection := bson.D{{Key: "answer", Value: 1}, {Key: "answerMeta", Value: 1}, {Key: "answerCount", Value: 1}, {Key: "kasResult", Value: 1}, {Key: "kasError", Value: 1}}
	cursor, err := r.responses.Find(ctx, bson.D{{Key: "questionId", Value: questionID}, {Key: "status", Value: "filled"}}, options.Find().SetProjection(projection).SetBatchSize(5000))
	if err != nil {
		fatal("responses: %v", err)
	}
	defer cursor.Close(ctx)
	byKey := map[string]*group{}
	var ordered []*group
	for cursor.Next(ctx) {
		document := cursor.Current
		count, answer, meta := document.Lookup("answerCount"), document.Lookup("answer"), document.Lookup("answerMeta")
		key := keyPart(count) + "\x00" + keyPart(answer) + "\x00" + keyPart(meta)
		id := document.Lookup("_id").ObjectID()
		entry := byKey[key]
		if entry == nil {
			entry = &group{count: copyValue(count), answer: copyValue(answer), meta: copyValue(meta), sample: id, stored: map[stored]int64{}, ordinal: len(ordered)}
			byKey[key] = entry
			ordered = append(ordered, entry)
		}
		if bytes.Compare(id[:], entry.sample[:]) < 0 {
			entry.sample = id
		}
		entry.stored[storedOf(document)]++
	}
	if err := cursor.Err(); err != nil {
		fatal("responses: %v", err)
	}
	sort.Slice(ordered, func(a, b int) bool {
		return bytes.Compare(ordered[a].sample[:], ordered[b].sample[:]) < 0
	})
	return ordered
}

func (r *runner) evaluateGroup(question *grading.Object, questionID string, entry *group) (outcome, uint32) {
	sampleHex := entry.sample.Hex()
	key := questionID + " " + sampleHex
	seed := hashText(questionID + "|" + sampleHex)
	if r.poison[key] {
		return outcome{Result: "TIMEOUT"}, seed
	}
	cas.SetRandomSource(mulberry32(seed))
	r.current.Store(inFlight{key: key, since: time.Now()})
	result := evaluate(r.evaluator, question, fromBSON(entry.count), fromBSON(entry.answer), fromBSON(entry.meta))
	r.current.Store(inFlight{})
	return result, seed
}

func sideOf(result string, has bool, text string) side {
	value := side{Result: result}
	if has {
		copied := text
		value.Error = &copied
	}
	return value
}

func (r *runner) processQuestion(ctx context.Context, document bson.Raw) {
	questionID, _ := document.Lookup("_id").StringValueOK()
	questionType, _ := document.Lookup("type").StringValueOK()
	question := documentValue(document)
	groups := r.loadGroups(ctx, questionID)
	counters := r.state.Stats.forType(questionType)
	expected := ""
	if questionType == "EQUATION" {
		expected = summarize(document.Lookup("answerLatex"))
	}
	for _, entry := range groups {
		got, seed := r.evaluateGroup(question, questionID, entry)
		counters.Groups++
		groupResult, groupFull := true, true
		for want, count := range entry.stored {
			counters.Responses += count
			resultMatch := want.result == got.Result
			fullMatch := resultMatch && want.hasErr == got.HasErr && want.err == got.Error
			if resultMatch {
				counters.ResultMatch += count
			} else {
				groupResult = false
				counters.Confusion[want.result+" -> "+got.Result] += count
			}
			if fullMatch {
				counters.FullMatch += count
			} else {
				groupFull = false
				pair := want.result + " [" + describeError(want.hasErr, want.err) + "] -> " + got.Result + " [" + describeError(got.HasErr, got.Error) + "]"
				if _, known := counters.ErrorPairs[pair]; known || len(counters.ErrorPairs) < 20000 {
					counters.ErrorPairs[pair] += count
				}
				storedSide := sideOf(want.result, want.hasErr, want.err)
				line, _ := json.Marshal(record{
					Question: questionID, Type: questionType, Sample: entry.sample.Hex(), Seed: seed, Count: count,
					Stored: &storedSide, Go: sideOf(got.Result, got.HasErr, got.Error),
					Answer: summarize(entry.answer), Expected: expected,
				})
				r.mismatches.Write(append(line, '\n'))
			}
		}
		if groupResult {
			counters.GroupResultMatch++
		}
		if groupFull {
			counters.GroupFullMatch++
		}
		if r.cfg.sample > 0 && int(seed%100000) < r.cfg.sample {
			line, _ := json.Marshal(record{Question: questionID, Type: questionType, Sample: entry.sample.Hex(), Seed: seed, Go: sideOf(got.Result, got.HasErr, got.Error)})
			r.samples.Write(append(line, '\n'))
		}
	}
	r.state.Stats.Questions++
	r.state.LastID = questionID
}

func (r *runner) run() {
	ctx := context.Background()
	client, err := mongo.Connect(ctx, options.Client().ApplyURI(r.cfg.uri))
	if err != nil {
		fatal("connect: %v", err)
	}
	defer client.Disconnect(ctx)
	database := client.Database(r.cfg.database)
	r.questions = database.Collection("questions")
	r.responses = database.Collection("responses")

	cas.SetDefaultDialect(cas.DialectPerseusCustom)
	r.evaluator = evaluatorOf(r.cfg)
	r.loadCheckpoint()
	r.loadPoison()
	r.mismatches = openAt(r.path("mismatches.jsonl"), r.state.MismatchOffset)
	r.samples = openAt(r.path("samples.jsonl"), r.state.SampleOffset)
	r.started = time.Now().Add(-time.Duration(r.state.Seconds * float64(time.Second)))
	if r.state.Done {
		fmt.Printf("shard %d already complete\n", r.cfg.shard)
		return
	}
	go r.watchdog()

	filter := bson.D{
		{Key: "found", Value: true},
		{Key: "usesKas", Value: true},
		{Key: "type", Value: bson.D{{Key: "$in", Value: bson.A{"EQUATION", "GRAPHING"}}}},
	}
	if r.cfg.only != "" {
		filter = append(filter, bson.E{Key: "type", Value: r.cfg.only})
	}
	if r.state.LastID != "" {
		filter = append(filter, bson.E{Key: "_id", Value: bson.D{{Key: "$gt", Value: r.state.LastID}}})
	}
	cursor, err := r.questions.Find(ctx, filter, options.Find().SetSort(bson.D{{Key: "_id", Value: 1}}).SetNoCursorTimeout(true).SetBatchSize(200))
	if err != nil {
		fatal("questions: %v", err)
	}
	defer cursor.Close(ctx)
	lastLog := time.Now()
	sinceSave := 0
	for cursor.Next(ctx) {
		document := append(bson.Raw(nil), cursor.Current...)
		id, _ := document.Lookup("_id").StringValueOK()
		if shardOf(id, r.cfg.shards) != r.cfg.shard {
			continue
		}
		r.processQuestion(ctx, document)
		sinceSave++
		if sinceSave >= 200 {
			r.saveCheckpoint()
			sinceSave = 0
		}
		if time.Since(lastLog) > 30*time.Second {
			lastLog = time.Now()
			fmt.Printf("shard %d: %s\n", r.cfg.shard, progressLine(&r.state.Stats, time.Since(r.started)))
		}
		if r.cfg.limit > 0 && r.state.Stats.Questions >= int64(r.cfg.limit) {
			break
		}
	}
	if err := cursor.Err(); err != nil {
		fatal("questions: %v", err)
	}
	r.state.Done = r.cfg.limit == 0
	r.saveCheckpoint()
	fmt.Printf("shard %d finished: %s\n", r.cfg.shard, progressLine(&r.state.Stats, time.Since(r.started)))
}

func progressLine(s *stats, elapsed time.Duration) string {
	var responses, groups, result int64
	for _, counters := range s.ByType {
		responses += counters.Responses
		groups += counters.Groups
		result += counters.ResultMatch
	}
	rate := 0.0
	if responses > 0 {
		rate = 100 * float64(result) / float64(responses)
	}
	return fmt.Sprintf("questions=%d groups=%d responses=%d resultMatch=%.4f%% elapsed=%s", s.Questions, groups, responses, rate, elapsed.Round(time.Second))
}

func supervise(cfg config, args []string) {
	executable, err := os.Executable()
	if err != nil {
		fatal("executable: %v", err)
	}
	var wait sync.WaitGroup
	var printing sync.Mutex
	for shard := 0; shard < cfg.shards; shard++ {
		wait.Add(1)
		go func(shard int) {
			defer wait.Done()
			for restarts := 0; ; restarts++ {
				command := exec.Command(executable, append([]string{"run", "-shard", strconv.Itoa(shard)}, args...)...)
				output, _ := command.StdoutPipe()
				command.Stderr = os.Stderr
				if err := command.Start(); err != nil {
					fatal("start shard %d: %v", shard, err)
				}
				scanner := bufio.NewScanner(output)
				for scanner.Scan() {
					printing.Lock()
					fmt.Println(scanner.Text())
					printing.Unlock()
				}
				err := command.Wait()
				if exit, ok := err.(*exec.ExitError); ok && exit.ExitCode() == 3 && restarts < 500 {
					continue
				}
				if err != nil {
					printing.Lock()
					fmt.Printf("shard %d stopped: %v\n", shard, err)
					printing.Unlock()
				}
				return
			}
		}(shard)
	}
	wait.Wait()
	printSummary(cfg)
}

func mergeCounts(into, from map[string]int64) {
	for key, value := range from {
		into[key] += value
	}
}

func topEntries(counts map[string]int64, limit int) []string {
	keys := make([]string, 0, len(counts))
	for key := range counts {
		keys = append(keys, key)
	}
	sort.Slice(keys, func(a, b int) bool {
		if counts[keys[a]] != counts[keys[b]] {
			return counts[keys[a]] > counts[keys[b]]
		}
		return keys[a] < keys[b]
	})
	if len(keys) > limit {
		keys = keys[:limit]
	}
	lines := make([]string, len(keys))
	for i, key := range keys {
		lines[i] = fmt.Sprintf("%10d  %s", counts[key], key)
	}
	return lines
}

func percent(part, whole int64) string {
	if whole == 0 {
		return "n/a"
	}
	return fmt.Sprintf("%.4f%%", 100*float64(part)/float64(whole))
}

func printSummary(cfg config) {
	total := stats{}
	complete := 0
	files, _ := filepath.Glob(filepath.Join(cfg.out, "shard*.checkpoint.json"))
	for _, file := range files {
		data, err := os.ReadFile(file)
		if err != nil {
			continue
		}
		state := checkpoint{}
		if json.Unmarshal(data, &state) != nil {
			continue
		}
		if state.Done {
			complete++
		}
		total.Questions += state.Stats.Questions
		for name, counters := range state.Stats.ByType {
			merged := total.forType(name)
			merged.Responses += counters.Responses
			merged.ResultMatch += counters.ResultMatch
			merged.FullMatch += counters.FullMatch
			merged.Groups += counters.Groups
			merged.GroupResultMatch += counters.GroupResultMatch
			merged.GroupFullMatch += counters.GroupFullMatch
			mergeCounts(merged.Confusion, counters.Confusion)
			mergeCounts(merged.ErrorPairs, counters.ErrorPairs)
		}
	}
	fmt.Printf("shards complete: %d of %d, questions: %d\n", complete, len(files), total.Questions)
	names := make([]string, 0, len(total.ByType))
	for name := range total.ByType {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		counters := total.ByType[name]
		fmt.Printf("\n%s\n", name)
		fmt.Printf("  responses %d: result match %s (%d differ), result+error match %s (%d differ)\n", counters.Responses,
			percent(counters.ResultMatch, counters.Responses), counters.Responses-counters.ResultMatch,
			percent(counters.FullMatch, counters.Responses), counters.Responses-counters.FullMatch)
		fmt.Printf("  unique answers %d: result match %s (%d differ), result+error match %s (%d differ)\n", counters.Groups,
			percent(counters.GroupResultMatch, counters.Groups), counters.Groups-counters.GroupResultMatch,
			percent(counters.GroupFullMatch, counters.Groups), counters.Groups-counters.GroupFullMatch)
		fmt.Println("  result differences (responses):")
		for _, line := range topEntries(counters.Confusion, 20) {
			fmt.Println("  " + line)
		}
		fmt.Println("  top differences including error text (responses):")
		for _, line := range topEntries(counters.ErrorPairs, 25) {
			fmt.Println("  " + line)
		}
	}
}

func inspect(cfg config, questionID string, sampleHex string) {
	ctx := context.Background()
	client, err := mongo.Connect(ctx, options.Client().ApplyURI(cfg.uri))
	if err != nil {
		fatal("connect: %v", err)
	}
	defer client.Disconnect(ctx)
	database := client.Database(cfg.database)
	r := &runner{cfg: cfg, questions: database.Collection("questions"), responses: database.Collection("responses"), poison: map[string]bool{}, evaluator: evaluatorOf(cfg)}
	cas.SetDefaultDialect(cas.DialectPerseusCustom)
	document, err := r.questions.FindOne(ctx, bson.D{{Key: "_id", Value: questionID}}).Raw()
	if err != nil {
		fatal("question: %v", err)
	}
	question := documentValue(document)
	for _, entry := range r.loadGroups(ctx, questionID) {
		if sampleHex != "" && entry.sample.Hex() != sampleHex {
			continue
		}
		got, seed := r.evaluateGroup(question, questionID, entry)
		for want, count := range entry.stored {
			fmt.Printf("%s seed=%d n=%d answer=%s\n  stored %s [%s]\n  go     %s [%s]\n", entry.sample.Hex(), seed, count, summarize(entry.answer),
				want.result, describeError(want.hasErr, want.err), got.Result, describeError(got.HasErr, got.Error))
		}
	}
}

func main() {
	if len(os.Args) < 2 {
		fatal("usage: parity run|all|summary|inspect [flags]")
	}
	mode := os.Args[1]
	cfg := config{}
	flags := flag.NewFlagSet(mode, flag.ExitOnError)
	flags.StringVar(&cfg.uri, "uri", "mongodb://127.0.0.1:27017", "")
	flags.StringVar(&cfg.database, "db", "kas_parity", "")
	flags.StringVar(&cfg.out, "out", "out", "")
	flags.IntVar(&cfg.shards, "shards", 10, "")
	flags.IntVar(&cfg.shard, "shard", 0, "")
	flags.IntVar(&cfg.limit, "limit", 0, "")
	flags.DurationVar(&cfg.timeout, "timeout", 30*time.Second, "")
	flags.IntVar(&cfg.maxLen, "maxlen", 0, "")
	flags.DurationVar(&cfg.maxTime, "timelimit", 0, "")
	flags.StringVar(&cfg.float, "float", "native", "")
	flags.IntVar(&cfg.sample, "sample", 0, "")
	flags.StringVar(&cfg.only, "type", "", "")
	flags.Parse(os.Args[2:])
	if err := os.MkdirAll(cfg.out, 0o755); err != nil {
		fatal("out: %v", err)
	}
	switch mode {
	case "run":
		(&runner{cfg: cfg}).run()
	case "all":
		supervise(cfg, os.Args[2:])
	case "summary":
		printSummary(cfg)
	case "inspect":
		if flags.NArg() < 1 {
			fatal("usage: parity inspect [flags] <questionId> [sampleId]")
		}
		sample := ""
		if flags.NArg() > 1 {
			sample = flags.Arg(1)
		}
		inspect(cfg, flags.Arg(0), sample)
	default:
		fatal("unknown mode %s", mode)
	}
}
