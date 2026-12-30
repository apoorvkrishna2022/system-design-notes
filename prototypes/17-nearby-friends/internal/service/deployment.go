package service

import "prototypes/17-nearby-friends/internal/hashring"

// Deployment is the set of connection servers behind a load balancer.
type Deployment struct {
	*Backend
	Servers []*ConnServer
}

// NewDeployment starts one ConnServer per name over a shared backend.
func NewDeployment(b *Backend, names ...string) *Deployment {
	d := &Deployment{Backend: b}
	for _, n := range names {
		d.Servers = append(d.Servers, NewConnServer(n, b))
	}
	return d
}

// Pick plays the load balancer: a user always lands on the same server, and a
// draining server is skipped. nil means every server is draining.
func (d *Deployment) Pick(user string) *ConnServer {
	start := int(hashring.Hash(user) % uint64(len(d.Servers)))
	for i := range d.Servers {
		if s := d.Servers[(start+i)%len(d.Servers)]; !s.Draining() {
			return s
		}
	}
	return nil
}

// AddFriend stores the friendship and tells the servers holding either user.
func (d *Deployment) AddFriend(a, b string) error {
	if err := d.Friends.Add(a, b); err != nil {
		return err
	}
	for _, s := range d.Servers {
		s.FriendAdded(a, b)
		s.FriendAdded(b, a)
	}
	return nil
}

// RemoveFriend is the reverse callback.
func (d *Deployment) RemoveFriend(a, b string) {
	d.Friends.Remove(a, b)
	for _, s := range d.Servers {
		s.FriendRemoved(a, b)
		s.FriendRemoved(b, a)
	}
}

// Server finds a connection server by name.
func (d *Deployment) Server(name string) *ConnServer {
	for _, s := range d.Servers {
		if s.Name == name {
			return s
		}
	}
	return nil
}
