(function () {
  var e = React.createElement;
  var Cy = window.Cy;

  function queryString(state) {
    var parts = [];
    if (state.city) parts.push("city=" + encodeURIComponent(state.city));
    if (state.kind) parts.push("kind=" + encodeURIComponent(state.kind));
    if (state.rooms) parts.push("rooms=" + encodeURIComponent(state.rooms));
    if (state.maxRent) parts.push("maxRent=" + encodeURIComponent(state.maxRent));
    if (state.furnished) parts.push("furnished=" + encodeURIComponent(state.furnished));
    return parts.length ? "?" + parts.join("&") : "";
  }

  Cy.Tenant = function (props) {
    var profileState = React.useState(Cy.readProfile("rent.tenant"));
    var profile = profileState[0];
    var setProfile = profileState[1];
    var nameState = React.useState("");
    var name = nameState[0];
    var setName = nameState[1];
    var cityState = React.useState(props.city || "");
    var city = cityState[0];
    var setCity = cityState[1];
    var kindState = React.useState("");
    var kind = kindState[0];
    var setKind = kindState[1];
    var roomsState = React.useState("");
    var rooms = roomsState[0];
    var setRooms = roomsState[1];
    var maxState = React.useState("");
    var maxRent = maxState[0];
    var setMax = maxState[1];
    var furnishedState = React.useState("");
    var furnished = furnishedState[0];
    var setFurnished = furnishedState[1];
    var noteState = React.useState("");
    var note = noteState[0];
    var setNote = noteState[1];
    var monthState = React.useState("");
    var moveIn = monthState[0];
    var setMoveIn = monthState[1];
    var listState = React.useState(null);
    var listings = listState[0];
    var setListings = listState[1];
    var requestState = React.useState([]);
    var requests = requestState[0];
    var setRequests = requestState[1];
    var pickedState = React.useState("");
    var picked = pickedState[0];
    var setPicked = pickedState[1];
    var savedState = React.useState(Cy.readProfile("rent.saved") || []);
    var saved = savedState[0];
    var setSaved = savedState[1];
    var catalogState = React.useState([]);
    var catalog = catalogState[0];
    var setCatalog = catalogState[1];
    var errState = React.useState("");
    var err = errState[0];
    var setErr = errState[1];

    React.useEffect(function () {
      if (!moveIn && props.months && props.months.length) {
        setMoveIn(props.months[0]);
      }
    }, [props.months]);

    function search(event) {
      if (event) event.preventDefault();
      Cy.api("/api/listings" + queryString({
        city: city,
        kind: kind,
        rooms: rooms,
        maxRent: maxRent,
        furnished: furnished
      })).then(function (res) {
        if (!res.ok) {
          setErr(res.data.error || "bad search");
          return;
        }
        var rows = res.data.listings || [];
        setListings(rows);
        if (picked && !rows.some(function (item) { return item.id === picked; })) {
          setPicked("");
        }
        setErr("");
      });
    }

    React.useEffect(function () {
      search();
      Cy.api("/api/listings").then(function (res) {
        if (res.ok) setCatalog(res.data.listings || []);
      });
    }, []);

    React.useEffect(function () {
      if (!profile) return undefined;
      var stop = false;
      function load() {
        Cy.api("/api/requests?tenant=" + encodeURIComponent(profile.id)).then(function (res) {
          if (!stop && res.ok) setRequests(res.data.requests || []);
        });
      }
      load();
      var timer = setInterval(load, 2000);
      return function () {
        stop = true;
        clearInterval(timer);
      };
    }, [profile ? profile.id : ""]);

    function savePerson(event) {
      event.preventDefault();
      Cy.post("/api/tenants", { name: name }).then(function (res) {
        if (!res.ok) {
          setErr(res.data.error || "bad name");
          return;
        }
        Cy.writeProfile("rent.tenant", res.data);
        setProfile(res.data);
        setErr("");
      });
    }

    function forget() {
      localStorage.removeItem("rent.tenant");
      setProfile(null);
      setRequests([]);
      setName("");
    }

    function ask(item) {
      if (!profile) {
        setErr("Add your name first");
        return;
      }
      Cy.post("/api/requests", {
        tenantId: profile.id,
        listingId: item.id,
        note: note,
        moveIn: moveIn
      }).then(function (res) {
        if (!res.ok) {
          setErr(res.data.error || "bad request");
          return;
        }
        setErr("");
        setNote("");
        setRequests([res.data].concat(requests));
      });
    }

    function toggleSave(id) {
      var next = saved.indexOf(id) >= 0 ? saved.filter(function (item) { return item !== id; }) : saved.concat([id]);
      setSaved(next);
      Cy.writeProfile("rent.saved", next);
    }

    function withdraw(item) {
      Cy.post("/api/requests/withdraw", { requestId: item.id, tenantId: profile.id }).then(function (res) {
        if (!res.ok) {
          setErr(res.data.error || "already decided");
          return;
        }
        setErr("");
      });
    }

    var rows = listings || [];
    var chosen = null;
    rows.forEach(function (item) {
      if (item.id === picked) chosen = item;
    });

    var detail = null;
    if (chosen) {
      detail = e("section", { className: "detail" },
        e("div", { className: Cy.wash(chosen.city) },
          e("p", { className: "pill" }, chosen.kind || "Flat"),
          e("h2", null, chosen.title),
          e("p", { className: "rent" }, Cy.money(chosen.rent)),
          e("p", null, chosen.city + " · " + chosen.street)
        ),
        e("div", { className: "copy" },
          e("p", { className: "meta" }, chosen.rooms + " rooms · " + Cy.floorLabel(chosen.floor) + (chosen.furnished ? " · Furnished" : " · Unfurnished")),
          chosen.about ? e("p", null, chosen.about) : e("p", { className: "quiet" }, "The landlord left no note."),
          e("p", { className: "meta" }, "Landlord " + chosen.landlordName),
          e(Cy.Field, { label: "Move in" },
            e("select", { value: moveIn, onChange: function (event) { setMoveIn(event.target.value); } }, Cy.options(props.months))
          ),
          e(Cy.Field, { label: "Note" },
            e("input", { value: note, placeholder: "From September", onChange: function (event) { setNote(event.target.value); } })
          ),
          e("button", {
            type: "button",
            className: "btn clay",
            disabled: !!chosen.taken,
            onClick: function () { ask(chosen); }
          }, chosen.taken ? "Taken" : "Ask to rent")
        )
      );
    }

    return e("div", null,
      e("div", { className: "head" },
        e("h2", { className: "list-title" }, city ? "Flats in " + city : "All flats"),
        profile ? e("button", { type: "button", className: "text-btn", onClick: forget }, profile.name + " · Not me") : null
      ),
      profile ? null : e("form", { className: "paper", onSubmit: savePerson },
        e(Cy.Field, { label: "Your name" },
          e("input", { value: name, onChange: function (event) { setName(event.target.value); } })
        ),
        e("button", { className: "btn", type: "submit" }, "Continue")
      ),
      e(Cy.Banner, { text: err }),
      e("form", { className: "filters", onSubmit: search },
        e(Cy.Field, { label: "City" },
          e("select", { value: city, onChange: function (event) { setCity(event.target.value); } }, Cy.options(props.cities, "Any city"))
        ),
        e(Cy.Field, { label: "Kind" },
          e("select", { value: kind, onChange: function (event) { setKind(event.target.value); } }, Cy.options(props.kinds, "Any kind"))
        ),
        e(Cy.Field, { label: "Rooms" },
          e("select", { value: rooms, onChange: function (event) { setRooms(event.target.value); } }, Cy.options(["1", "2", "3", "4"], "Any"))
        ),
        e(Cy.Field, { label: "Max rent" },
          e("input", { value: maxRent, onChange: function (event) { setMax(event.target.value); } })
        ),
        e(Cy.Field, { label: "Furnished" },
          e("select", { value: furnished, onChange: function (event) { setFurnished(event.target.value); } },
            e("option", { value: "" }, "Any"),
            e("option", { value: "yes" }, "Yes"),
            e("option", { value: "no" }, "No")
          )
        ),
        e("button", { className: "btn", type: "submit" }, "Search")
      ),
      detail,
      listings === null ? e("p", { className: "quiet" }, "Loading the flats.") : rows.length ? e("div", { className: "cards" }, rows.map(function (item) {
        return e(Cy.Card, {
          key: item.id,
          item: item,
          saved: saved.indexOf(item.id) >= 0,
          extra: e("div", { className: "row" },
            e("button", { type: "button", className: "btn small", onClick: function () { setPicked(item.id); } }, "Look"),
            e("button", {
              type: "button",
              className: "btn ghost small",
              onClick: function () { toggleSave(item.id); }
            }, saved.indexOf(item.id) >= 0 ? "Saved" : "Save"),
            item.taken ? e("span", { className: "pill" }, "Taken") : null
          )
        });
      })) : e("div", { className: "empty" },
        e("strong", null, "No flats match"),
        e("p", null, "Try another city, or a higher rent.")
      ),
      e("section", { className: "latest" },
        e("h2", null, "Saved"),
        catalog.filter(function (item) { return saved.indexOf(item.id) >= 0; }).length ? e("div", { className: "cards" }, catalog.filter(function (item) {
          return saved.indexOf(item.id) >= 0;
        }).map(function (item) {
          return e(Cy.Card, {
            key: "saved-" + item.id,
            item: item,
            saved: true,
            extra: e("div", { className: "row" },
              e("button", { type: "button", className: "btn ghost small", onClick: function () { toggleSave(item.id); } }, "Remove")
            )
          });
        })) : e("p", { className: "quiet" }, "Save a flat and it stays on this computer."),
        e("h2", null, "Your requests"),
        requests.length ? e("div", { className: "stack" }, requests.map(function (item) {
          return e("article", { className: "letter " + item.status, key: item.id },
            e("div", { className: "head" },
              e("strong", null, item.title),
              e("span", { className: "pill " + item.status }, Cy.words[item.status] || item.status)
            ),
            e("p", { className: "meta" }, item.city + " · " + Cy.money(item.rent) + (item.moveIn ? " · " + item.moveIn : "") + (item.note ? " · " + item.note : "")),
            item.status === "pending" ? e("div", { className: "row" },
              e("button", { type: "button", className: "btn ghost small", onClick: function () { withdraw(item); } }, "Withdraw")
            ) : null
          );
        })) : e("p", { className: "quiet" }, "You have not asked for a flat yet.")
      )
    );
  };
})();
