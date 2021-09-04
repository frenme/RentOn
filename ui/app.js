(function () {
  var e = React.createElement;

  function api(url, options) {
    return fetch(url, options).then(function (response) {
      return response.json().then(function (data) {
        return { ok: response.ok, data: data };
      }, function () {
        return { ok: false, data: { error: "bad response" } };
      });
    }, function () {
      return { ok: false, data: { error: "network" } };
    });
  }

  function post(url, body) {
    return api(url, {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify(body)
    });
  }

  function readProfile(key) {
    try {
      var raw = localStorage.getItem(key);
      return raw ? JSON.parse(raw) : null;
    } catch (err) {
      return null;
    }
  }

  function writeProfile(key, value) {
    localStorage.setItem(key, JSON.stringify(value));
  }

  function Banner(props) {
    if (!props.text) {
      return null;
    }
    return e("p", { className: "err" }, props.text);
  }

  function cityOptions(cities) {
    return [e("option", { key: "any", value: "" }, "Any city")].concat(cities.map(function (city) {
      return e("option", { key: city, value: city }, city);
    }));
  }

  function roomOptions() {
    return [1, 2, 3, 4].map(function (count) {
      return e("option", { key: String(count), value: String(count) }, String(count));
    });
  }

  function ListingCard(props) {
    var item = props.item;
    return e("article", { className: "item" },
      e("div", { className: "item-top" },
        e("h3", null, item.title),
        e("span", { className: "rent" }, item.rent + " EUR")
      ),
      e("p", { className: "meta" }, item.city + " · " + item.street + " · " + item.rooms + " rooms · " + item.landlordName),
      props.extra || null
    );
  }

  function Landlord(props) {
    var profileState = React.useState(readProfile("rent.landlord"));
    var profile = profileState[0];
    var setProfile = profileState[1];
    var nameState = React.useState(profile ? profile.name : "");
    var name = nameState[0];
    var setName = nameState[1];
    var titleState = React.useState("");
    var title = titleState[0];
    var setTitle = titleState[1];
    var cityState = React.useState(props.cities[0] || "Limassol");
    var city = cityState[0];
    var setCity = cityState[1];
    var streetState = React.useState("");
    var street = streetState[0];
    var setStreet = streetState[1];
    var roomsState = React.useState("2");
    var rooms = roomsState[0];
    var setRooms = roomsState[1];
    var rentState = React.useState("900");
    var rent = rentState[0];
    var setRent = rentState[1];
    var listingsState = React.useState([]);
    var listings = listingsState[0];
    var setListings = listingsState[1];
    var requestsState = React.useState([]);
    var requests = requestsState[0];
    var setRequests = requestsState[1];
    var errState = React.useState("");
    var err = errState[0];
    var setErr = errState[1];

    React.useEffect(function () {
      if (props.cities.length && props.cities.indexOf(city) < 0) {
        setCity(props.cities[0]);
      }
    }, [props.cities]);

    function loadMine(id) {
      api("/api/listings?landlord=" + encodeURIComponent(id)).then(function (res) {
        if (res.ok) {
          setListings(res.data.listings || []);
        }
      });
      api("/api/requests?landlord=" + encodeURIComponent(id)).then(function (res) {
        if (res.ok) {
          setRequests(res.data.requests || []);
        }
      });
    }

    React.useEffect(function () {
      if (!profile) {
        return undefined;
      }
      var stop = false;
      function load() {
        if (stop) {
          return;
        }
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
      post("/api/landlords", { name: name }).then(function (res) {
        if (!res.ok) {
          setErr(res.data.error || "bad name");
          return;
        }
        writeProfile("rent.landlord", res.data);
        setProfile(res.data);
        setErr("");
      });
    }

    function addFlat(event) {
      event.preventDefault();
      post("/api/listings", {
        landlordId: profile.id,
        title: title,
        city: city,
        street: street,
        rooms: Number(rooms),
        rent: Number(rent)
      }).then(function (res) {
        if (!res.ok) {
          setErr(res.data.error || "bad flat");
          return;
        }
        setErr("");
        setTitle("");
        setStreet("");
        loadMine(profile.id);
      });
    }

    function decide(item, accept) {
      post("/api/requests/decide", {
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

    return e("section", { className: "panel" },
      e("div", { className: "panel-head" },
        e("h2", null, "Landlord"),
        e("button", { type: "button", className: "btn btn-link", onClick: props.onHome }, "Home")
      ),
      e(Banner, { text: err }),
      profile ? null : e("form", { onSubmit: savePerson },
        e("label", { className: "field" }, "Name",
          e("input", { className: "form-control", value: name, onChange: function (event) { setName(event.target.value); } })
        ),
        e("button", { className: "btn btn-primary", type: "submit" }, "Continue")
      ),
      profile ? e("form", { onSubmit: addFlat },
        e("p", { className: "who" }, profile.name),
        e("label", { className: "field" }, "Title",
          e("input", { className: "form-control", value: title, onChange: function (event) { setTitle(event.target.value); } })
        ),
        e("label", { className: "field" }, "City",
          e("select", { className: "form-control", value: city, onChange: function (event) { setCity(event.target.value); } },
            props.cities.map(function (item) { return e("option", { key: item, value: item }, item); })
          )
        ),
        e("label", { className: "field" }, "Street",
          e("input", { className: "form-control", value: street, onChange: function (event) { setStreet(event.target.value); } })
        ),
        e("label", { className: "field" }, "Rooms",
          e("select", { className: "form-control", value: rooms, onChange: function (event) { setRooms(event.target.value); } }, roomOptions())
        ),
        e("label", { className: "field" }, "Rent EUR per month",
          e("input", { className: "form-control", value: rent, onChange: function (event) { setRent(event.target.value); } })
        ),
        e("button", { className: "btn btn-primary", type: "submit" }, "Add flat")
      ) : null,
      profile ? e("div", null,
        e("h2", null, "Your flats"),
        listings.length ? null : e("p", { className: "empty" }, "No flats yet."),
        listings.map(function (item) {
          return e(ListingCard, { key: item.id, item: item });
        }),
        e("h2", null, "Requests"),
        requests.length ? null : e("p", { className: "empty" }, "No requests yet."),
        requests.map(function (item) {
          return e("article", { className: "item", key: item.id },
            e("div", { className: "item-top" },
              e("strong", null, item.tenantName + " · " + item.title),
              e("span", { className: "pill " + item.status }, item.status)
            ),
            e("p", { className: "meta" }, item.city + " · " + item.rent + " EUR" + (item.note ? " · " + item.note : "")),
            item.status === "pending" ? e("div", { className: "row-actions" },
              e("button", { type: "button", className: "btn btn-primary btn-sm", onClick: function () { decide(item, true); } }, "Accept"),
              e("button", { type: "button", className: "btn btn-outline-secondary btn-sm", onClick: function () { decide(item, false); } }, "Decline")
            ) : null
          );
        })
      ) : null
    );
  }

  function Tenant(props) {
    var profileState = React.useState(readProfile("rent.tenant"));
    var profile = profileState[0];
    var setProfile = profileState[1];
    var nameState = React.useState(profile ? profile.name : "");
    var name = nameState[0];
    var setName = nameState[1];
    var cityState = React.useState("");
    var city = cityState[0];
    var setCity = cityState[1];
    var roomsState = React.useState("");
    var rooms = roomsState[0];
    var setRooms = roomsState[1];
    var maxState = React.useState("");
    var maxRent = maxState[0];
    var setMax = maxState[1];
    var noteState = React.useState("");
    var note = noteState[0];
    var setNote = noteState[1];
    var listingsState = React.useState([]);
    var listings = listingsState[0];
    var setListings = listingsState[1];
    var requestsState = React.useState([]);
    var requests = requestsState[0];
    var setRequests = requestsState[1];
    var errState = React.useState("");
    var err = errState[0];
    var setErr = errState[1];

    function search(event) {
      if (event) {
        event.preventDefault();
      }
      var query = [];
      if (city) {
        query.push("city=" + encodeURIComponent(city));
      }
      if (rooms) {
        query.push("rooms=" + encodeURIComponent(rooms));
      }
      if (maxRent) {
        query.push("maxRent=" + encodeURIComponent(maxRent));
      }
      var url = "/api/listings" + (query.length ? "?" + query.join("&") : "");
      api(url).then(function (res) {
        if (!res.ok) {
          setErr(res.data.error || "bad search");
          return;
        }
        setErr("");
        setListings(res.data.listings || []);
      });
    }

    function loadRequests(id) {
      api("/api/requests?tenant=" + encodeURIComponent(id)).then(function (res) {
        if (res.ok) {
          setRequests(res.data.requests || []);
        }
      });
    }

    React.useEffect(function () {
      search();
    }, []);

    React.useEffect(function () {
      if (!profile) {
        return undefined;
      }
      var stop = false;
      function load() {
        api("/api/requests?tenant=" + encodeURIComponent(profile.id)).then(function (res) {
          if (!stop && res.ok) {
            setRequests(res.data.requests || []);
          }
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
      post("/api/tenants", { name: name }).then(function (res) {
        if (!res.ok) {
          setErr(res.data.error || "bad name");
          return;
        }
        writeProfile("rent.tenant", res.data);
        setProfile(res.data);
        setErr("");
      });
    }

    function ask(item) {
      if (!profile) {
        setErr("Add your name first");
        return;
      }
      post("/api/requests", { tenantId: profile.id, listingId: item.id, note: note }).then(function (res) {
        if (!res.ok) {
          setErr(res.data.error || "bad request");
          return;
        }
        setErr("");
        loadRequests(profile.id);
      });
    }

    return e("section", { className: "panel" },
      e("div", { className: "panel-head" },
        e("h2", null, "Tenant"),
        e("button", { type: "button", className: "btn btn-link", onClick: props.onHome }, "Home")
      ),
      e(Banner, { text: err }),
      profile ? e("p", { className: "who" }, profile.name) : e("form", { onSubmit: savePerson },
        e("label", { className: "field" }, "Name",
          e("input", { className: "form-control", value: name, onChange: function (event) { setName(event.target.value); } })
        ),
        e("button", { className: "btn btn-primary", type: "submit" }, "Continue")
      ),
      e("form", { className: "filters", onSubmit: search },
        e("label", { className: "field" }, "City",
          e("select", { className: "form-control", value: city, onChange: function (event) { setCity(event.target.value); } }, cityOptions(props.cities))
        ),
        e("label", { className: "field" }, "Rooms",
          e("select", { className: "form-control", value: rooms, onChange: function (event) { setRooms(event.target.value); } },
            [e("option", { key: "any", value: "" }, "Any")].concat(roomOptions())
          )
        ),
        e("label", { className: "field" }, "Max rent",
          e("input", { className: "form-control", value: maxRent, onChange: function (event) { setMax(event.target.value); } })
        ),
        e("button", { className: "btn btn-primary", type: "submit" }, "Search")
      ),
      e("label", { className: "field" }, "Note for the landlord",
        e("input", { className: "form-control", value: note, onChange: function (event) { setNote(event.target.value); } })
      ),
      listings.length ? null : e("p", { className: "empty" }, "No flats match."),
      listings.map(function (item) {
        return e(ListingCard, {
          key: item.id,
          item: item,
          extra: e("div", { className: "row-actions" },
            e("button", { type: "button", className: "btn btn-outline-primary btn-sm", onClick: function () { ask(item); } }, "Ask to rent")
          )
        });
      }),
      e("h2", null, "Your requests"),
      requests.length ? null : e("p", { className: "empty" }, "No requests yet."),
      requests.map(function (item) {
        return e("article", { className: "item", key: item.id },
          e("div", { className: "item-top" },
            e("strong", null, item.title),
            e("span", { className: "pill " + item.status }, item.status)
          ),
          e("p", { className: "meta" }, item.city + " · " + item.rent + " EUR")
        );
      })
    );
  }

  function Home(props) {
    return e("section", { className: "home" },
      e("h1", null, "Flats in Cyprus"),
      e("p", { className: "lead" }, "A landlord lists a flat. A tenant searches and asks to rent it. Nothing here takes a payment."),
      e("div", { className: "choices" },
        e("button", { type: "button", className: "choice", onClick: function () { props.onPick("landlord"); } },
          e("strong", null, "I have a flat"),
          e("span", null, "Add a listing and answer requests.")
        ),
        e("button", { type: "button", className: "choice", onClick: function () { props.onPick("tenant"); } },
          e("strong", null, "I need a flat"),
          e("span", null, "Search by city, rooms, and rent.")
        )
      )
    );
  }

  function App() {
    var viewState = React.useState("home");
    var view = viewState[0];
    var setView = viewState[1];
    var cityState = React.useState([]);
    var cities = cityState[0];
    var setCities = cityState[1];
    React.useEffect(function () {
      api("/api/cities").then(function (res) {
        if (res.ok) {
          setCities(res.data.cities || []);
        }
      });
    }, []);
    var body = e(Home, { onPick: setView });
    if (view === "landlord") {
      body = e(Landlord, { cities: cities, onHome: function () { setView("home"); } });
    } else if (view === "tenant") {
      body = e(Tenant, { cities: cities, onHome: function () { setView("home"); } });
    }
    return e("div", null,
      e("header", { className: "top" },
        e("div", { className: "wrap top-inner" },
          e("span", { className: "brand" }, "Cyprus flats"),
          e("span", { className: "local" }, "This computer only")
        )
      ),
      e("main", { className: "wrap" }, body)
    );
  }

  ReactDOM.render(e(App), document.getElementById("root"));
})();
