(function () {
  var e = React.createElement;
  var Cy = window.Cy;

  function floors() {
    var rows = [];
    var floor;
    for (floor = 0; floor <= 8; floor += 1) {
      rows.push(e("option", { key: String(floor), value: String(floor) }, Cy.floorLabel(floor)));
    }
    return rows;
  }

  Cy.Landlord = function (props) {
    var profileState = React.useState(Cy.readProfile("rent.landlord"));
    var profile = profileState[0];
    var setProfile = profileState[1];
    var nameState = React.useState("");
    var name = nameState[0];
    var setName = nameState[1];
    var titleState = React.useState("");
    var title = titleState[0];
    var setTitle = titleState[1];
    var cityState = React.useState("");
    var city = cityState[0];
    var setCity = cityState[1];
    var streetState = React.useState("");
    var street = streetState[0];
    var setStreet = streetState[1];
    var kindState = React.useState("");
    var kind = kindState[0];
    var setKind = kindState[1];
    var roomsState = React.useState("2");
    var rooms = roomsState[0];
    var setRooms = roomsState[1];
    var floorState = React.useState("1");
    var floor = floorState[0];
    var setFloor = floorState[1];
    var rentState = React.useState("900");
    var rent = rentState[0];
    var setRent = rentState[1];
    var furnishedState = React.useState(false);
    var furnished = furnishedState[0];
    var setFurnished = furnishedState[1];
    var aboutState = React.useState("");
    var about = aboutState[0];
    var setAbout = aboutState[1];
    var listState = React.useState([]);
    var listings = listState[0];
    var setListings = listState[1];
    var requestState = React.useState([]);
    var requests = requestState[0];
    var setRequests = requestState[1];
    var errState = React.useState("");
    var err = errState[0];
    var setErr = errState[1];

    React.useEffect(function () {
      if (!city && props.cities && props.cities.length) {
        setCity(props.cities.indexOf("Limassol") >= 0 ? "Limassol" : props.cities[0]);
      }
      if (!kind && props.kinds && props.kinds.length) {
        setKind(props.kinds[0]);
      }
    }, [props.cities, props.kinds]);

    function loadMine(id) {
      Cy.api("/api/listings?landlord=" + encodeURIComponent(id)).then(function (res) {
        if (res.ok) setListings(res.data.listings || []);
      });
      Cy.api("/api/requests?landlord=" + encodeURIComponent(id)).then(function (res) {
        if (res.ok) setRequests(res.data.requests || []);
      });
    }

    React.useEffect(function () {
      if (!profile) return undefined;
      var stop = false;
      function load() {
        if (stop) return;
        loadMine(profile.id);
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
      Cy.post("/api/landlords", { name: name }).then(function (res) {
        if (!res.ok) {
          setErr(res.data.error || "bad name");
          return;
        }
        Cy.writeProfile("rent.landlord", res.data);
        setProfile(res.data);
        setErr("");
      });
    }

    function addFlat(event) {
      event.preventDefault();
      Cy.post("/api/listings", {
        landlordId: profile.id,
        title: title,
        city: city,
        street: street,
        kind: kind,
        about: about,
        rooms: Number(rooms),
        floor: Number(floor),
        rent: Number(rent),
        furnished: furnished
      }).then(function (res) {
        if (!res.ok) {
          setErr(res.data.error || "bad flat");
          return;
        }
        setErr("");
        setTitle("");
        setStreet("");
        setAbout("");
        loadMine(profile.id);
      });
    }

    function decide(item, accept) {
      Cy.post("/api/requests/decide", {
        requestId: item.id,
        landlordId: profile.id,
        accept: accept
      }).then(function (res) {
        if (!res.ok) {
          setErr(res.data.error || "already decided");
          return;
        }
        setErr("");
        loadMine(profile.id);
      });
    }

    function forget() {
      localStorage.removeItem("rent.landlord");
      setProfile(null);
      setListings([]);
      setRequests([]);
      setName("");
    }

    var pending = 0;
    requests.forEach(function (item) {
      if (item.status === "pending") pending += 1;
    });

    var form = e("form", { className: "paper", onSubmit: savePerson },
      e("h2", null, "Your name"),
      e(Cy.Field, { label: "Name" },
        e("input", { value: name, onChange: function (event) { setName(event.target.value); } })
      ),
      e(Cy.Banner, { text: err }),
      e("button", { className: "btn block", type: "submit" }, "Continue")
    );
    if (profile) {
      form = e("form", { className: "paper", onSubmit: addFlat },
        e("div", { className: "head" },
          e("h2", null, profile.name),
          e("button", { type: "button", className: "text-btn", onClick: forget }, "Not me")
        ),
        e("p", { className: "quiet" }, pending === 0 ? "Nothing new is waiting." : pending + (pending === 1 ? " request is waiting." : " requests are waiting.")),
        e(Cy.Field, { label: "Title" },
          e("input", { value: title, onChange: function (event) { setTitle(event.target.value); } })
        ),
        e("div", { className: "grid-2" },
          e(Cy.Field, { label: "Kind" },
            e("select", { value: kind, onChange: function (event) { setKind(event.target.value); } }, Cy.options(props.kinds))
          ),
          e(Cy.Field, { label: "City" },
            e("select", { value: city, onChange: function (event) { setCity(event.target.value); } }, Cy.options(props.cities))
          )
        ),
        e(Cy.Field, { label: "Street" },
          e("input", { value: street, onChange: function (event) { setStreet(event.target.value); } })
        ),
        e("div", { className: "grid-2" },
          e(Cy.Field, { label: "Rooms" },
            e("select", { value: rooms, onChange: function (event) { setRooms(event.target.value); } }, Cy.options(["1", "2", "3", "4"]))
          ),
          e(Cy.Field, { label: "Floor" },
            e("select", { value: floor, onChange: function (event) { setFloor(event.target.value); } }, floors())
          )
        ),
        e(Cy.Field, { label: "Rent EUR per month" },
          e("input", { value: rent, onChange: function (event) { setRent(event.target.value); } })
        ),
        e("label", { className: "check" },
          e("input", { type: "checkbox", checked: furnished, onChange: function (event) { setFurnished(event.target.checked); } }),
          e("span", null, "Furnished")
        ),
        e(Cy.Field, { label: "About" },
          e("input", { value: about, placeholder: "Balcony and a quiet street", onChange: function (event) { setAbout(event.target.value); } })
        ),
        e(Cy.Banner, { text: err }),
        e("button", { className: "btn block", type: "submit" }, "Add flat")
      );
    }

    return e("div", { className: "studio" },
      form,
      e("div", null,
        e("h2", { className: "list-title" }, "Your flats"),
        listings.length ? e("div", { className: "stack" }, listings.map(function (item) {
          return e(Cy.Card, { key: item.id, item: item });
        })) : e("div", { className: "empty" },
          e("strong", null, "No flats yet"),
          e("p", null, "Add a street, a rent, and the city.")
        ),
        e("h2", { className: "list-title" }, "Requests"),
        requests.length ? e("div", null, requests.map(function (item) {
          return e("article", { className: "letter " + item.status, key: item.id },
            e("div", { className: "head" },
              e("strong", null, item.tenantName + " · " + item.title),
              e("span", { className: "pill " + item.status }, Cy.words[item.status] || item.status)
            ),
            e("p", { className: "meta" }, item.city + " · " + Cy.money(item.rent) + (item.moveIn ? " · " + item.moveIn : "") + (item.note ? " · " + item.note : "")),
            item.status === "pending" ? e("div", { className: "row" },
              e("button", { type: "button", className: "btn small", onClick: function () { decide(item, true); } }, "Accept"),
              e("button", { type: "button", className: "btn ghost small", onClick: function () { decide(item, false); } }, "Decline")
            ) : null
          );
        })) : e("p", { className: "quiet" }, "No requests yet.")
      )
    );
  };
})();
