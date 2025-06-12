package utils

import (
	"container/list"
	"sync"
)

type EntradaTLB struct {
	PID             int
	Pagina          int
	Marco           int
	DireccionLogica int
}

type TLB struct {
	entradas  *list.List
	capacidad int
	mutex     sync.Mutex
}

var TLBGlobal *TLB

// Inicializa la TLB con una capacidad máxima y con una cantidad fija de entradas
func InitTLB(capacidad int, cantidad int) {
	TLBGlobal = &TLB{
		entradas:  list.New(),
		capacidad: capacidad,
	}
}

// Buscar en la TLB una página, devuelve el marco o -1 si no se encuentra
func (t *TLB) Buscar(pid int, pagina int) (int, bool) {
	t.mutex.Lock()
	defer t.mutex.Unlock()

	for e := t.entradas.Front(); e != nil; e = e.Next() {
		entrada := e.Value.(EntradaTLB)
		if entrada.PID == pid && entrada.Pagina == pagina {
			return entrada.Marco, true
		}
	}
	return -1, false
}

// Agrega una nueva entrada (o reemplaza si la TLB está llena)
func (t *TLB) Agregar(pid int, pagina int, marco int) {
	t.mutex.Lock()
	defer t.mutex.Unlock()

	// Si ya existe, eliminarla primero (opcional, según política)
	for e := t.entradas.Front(); e != nil; e = e.Next() {
		entrada := e.Value.(EntradaTLB)
		if entrada.PID == pid && entrada.Pagina == pagina {
			t.entradas.Remove(e)
			break
		}
	}

	// Si está llena, eliminar la más antigua (FIFO)
	if t.entradas.Len() >= t.capacidad {
		t.entradas.Remove(t.entradas.Front())
	}

	// Insertar nueva entrada al final
	t.entradas.PushBack(EntradaTLB{PID: pid, Pagina: pagina, Marco: marco})
}
