package plant

func (p *Plant) Save() error {
	if err := p.Field.SaveMirrors(); err != nil {
		return err
	}
	if err := p.Receiver.Save(p.Store); err != nil {
		return err
	}
	if err := p.Salt.Save(p.Store); err != nil {
		return err
	}
	return nil
}

func (p *Plant) Restore() error {
	if err := p.Field.LoadMirrors(); err != nil {
		return err
	}
	if err := p.Receiver.Restore(p.Store); err != nil {
		return err
	}
	if err := p.Salt.Restore(p.Store); err != nil {
		return err
	}
	return nil
}
