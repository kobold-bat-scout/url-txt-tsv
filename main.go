package main
import ("bufio"; "fmt"; "net"; "net/url"; "os")
func main() {
	w := bufio.NewWriter(os.Stdout)
	for _, raw := range os.Args[1:] {
		u, err := url.Parse(raw)
		if err != nil { continue }
		txts, _ := net.LookupTXT(u.Hostname())
		for _, t := range txts { fmt.Fprintf(w, "%s\t%s\n", u.Hostname(), t); w.Flush() }
	}
}