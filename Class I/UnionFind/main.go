package unionfind

type UF struct {
	id []int
	n int
	count int
}

func NewUF(n int) *UF {
	uf := &UF{
		id: make([]int, n),
		n: n,
		count: n,
	}

	for i := 0; i < n; i++ {
		uf.id[i] = i
	}

	return uf
}

func (uf *UF) Count() int {
	return uf.count
}

func (uf * UF) Connected(p, q int) bool {
	return uf.Find(p) == uf.Find(q)
}

func (uf * UF) Find(p int) int {
	return 0
}

func (uf *UF) Union(p, q int) {
	
}
