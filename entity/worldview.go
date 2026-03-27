package entity

type WorldView interface {
	GetEntities(tag string) []Entity
	GetFirstEntity(tag string) (Entity, bool)
}
