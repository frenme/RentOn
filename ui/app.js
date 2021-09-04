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

  function Landlord(props) {
    var profileState = React.useState(readProfile("rent.landlord"));
    var profile = profileState[0];
    var setProfile = profileState[1];
    var nameState = React.useState("");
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
    var errState = React.useState("");
    var err = errState[0];
    var setErr = errState[1];

    function loadMine(id) {
      api("/api/listings?landlord=" + encodeURIComponent(id)).then(function (res) {
        if (res.ok) {
          setListings(res.data.listings || []);
        }
      });
    }

    React.useEffect(function () {
      if (profile) {
        loadMine(profile.id);
      }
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
        loadMine(profile.id);
      });
    }

    return e("section", { className: "panel" },
      e("h2", null, "Landlord"),
      err ? e("p", { className: "err" }, err) : null,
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
          e("select", { className: "form-control", value: rooms, onChange: function (event) { setRooms(event.target.value); } },
            [1, 2, 3, 4].map(function (count) {
              return e("option", { key: String(count), value: String(count) }, String(count));
            })
          )
        ),
        e("label", { className: "field" }, "Rent EUR per month",
          e("input", { className: "form-control", value: rent, onChange: function (event) { setRent(event.target.value); } })
        ),
        e("button", { className: "btn btn-primary", type: "submit" }, "Add flat")
      ) : null,
      listings.map(function (item) {
        return e("article", { className: "item", key: item.id },
          e("strong", null, item.title),
          e("p", { className: "meta" }, item.city + " · " + item.street + " · " + item.rent + " EUR")
        );
      })
    );
  }

  function App() {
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
    return e("main", { className: "wrap" },
      e("h1", null, "Cyprus flats"),
      e(Landlord, { cities: cities })
    );
  }

  ReactDOM.render(e(App), document.getElementById("root"));
})();
