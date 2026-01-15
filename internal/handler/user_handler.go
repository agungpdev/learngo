// Package handler
package handler

type userhandler struct {
	service *services.userservice
}

func newuserhandler(service *services.userservice) *userhandler {
	return &userhandler{service: service}
}

func (h *userhandler) registerhandler(mux *http.servemux) {
	mux.handlefunc("post /users", h.registeruser)
	mux.handlefunc("get /users", h.getall)
}

func (h *userhandler) getall(w http.responsewriter, r *http.request) {
	user, err := h.service.getall(r.context())
	if err != nil {
		http.error(w, err.error(), http.statusbadrequest)
		return
	}
	json.newencoder(w).encode(user)
}

func (h *userhandler) registeruser(w http.responsewriter, r *http.request) {
	var model entity.users
	if err := json.newdecoder(r.body).decode(&model); err != nil {
		http.error(w, err.error(), http.statusbadrequest)
		return

	}

	user := h.service.registeruser(r.context(), model)
	w.writeheader(http.statuscreated)
	json.newencoder(w).encode(user)

}

func (h *userhandler) getbyid(w http.responsewriter, r *http.request) {
	id, _ := strconv.atoi(r.pathvalue("id"))

	user, err := h.service.getuser(id)
	if err != nil {
		http.error(w, err.error(), http.statusnotfound)
		return
	}

	json.newencoder(w).encode(user)
}

func (h *userhandler) update(w http.responsewriter, r *http.request) {
	id, _ := strconv.atoi(r.pathvalue("id"))

	var u models.user
	if err := json.newdecoder(r.body).decode(&u); err != nil {
		http.error(w, err.error(), http.statusbadrequest)
		return
	}

	user, err := h.service.updateuser(id, u)
	if err != nil {
		http.error(w, err.error(), http.statusnotfound)
		return
	}

	json.newencoder(w).encode(user)
}

func (h *userhandler) delete(w http.responsewriter, r *http.request) {
	id, _ := strconv.atoi(r.pathvalue("id"))

	if err := h.service.deleteuser(id); err != nil {
		http.error(w, err.error(), http.statusnotfound)
		return
	}

	w.writeheader(http.statusnocontent)
}
