package toy

// Toy экспортируемый тип.
type Toy struct {
	Name   string  // Экспортированное поле.
	Weight float64 // Экспортированное поле.
	onHand int     // Неэкспортированное поле.
	sold   int     // Неэкспортированное поле.
}

// New фабричная функция для создания нового значения Toy.
func New(name string, weight float64) *Toy {
	return &Toy{
		Name:   name,
		Weight: weight,
		// onHand и sold инициализируются нулями по умолчанию.
	}
}

// OnHand возвращает значение неэкспортированного поля onHand.
func (t *Toy) OnHand() int {
	return t.onHand
}

// Sold возвращает значение неэкспортированного поля sold.
func (t *Toy) Sold() int {
	return t.sold
}

// SetOnHand устанавливает значение неэкспортированного поля onHand.
func (t *Toy) SetOnHand(count int) {
	t.onHand = count
}

// SetSold устанавливает значение неэкспортированного поля sold.
func (t *Toy) SetSold(count int) {
	t.sold = count
}
