(function () {
  var e = React.createElement;
  var Cy = window.Cy;

  function Shell(props) {
    return e("div", null,
      e("header", { className: "mast" },
        e("button", { type: "button", className: "brand", onClick: props.onHome }, "Cyprus flats"),
        e("nav", null,
          e("button", {
            type: "button",
            className: props.view === "tenant" ? "nav on" : "nav",
            onClick: function () { props.onPick("tenant"); }
          }, "Find a flat"),
          e("button", {
            type: "button",
            className: props.view === "landlord" ? "nav on" : "nav",
            onClick: function () { props.onPick("landlord"); }
          }, "List a flat")
        )
      ),
      e("main", { className: "page" }, props.children)
    );
  }

  function App() {
    var viewState = React.useState("home");
    var view = viewState[0];
    var setView = viewState[1];
    var cityState = React.useState("");
    var startCity = cityState[0];
    var setStartCity = cityState[1];
    var metaState = React.useState({ cities: [], kinds: [], months: [] });
    var meta = metaState[0];
    var setMeta = metaState[1];

    React.useEffect(function () {
      Cy.api("/api/cities").then(function (res) {
        if (res.ok) {
          setMeta({
            cities: res.data.cities || [],
            kinds: res.data.kinds || [],
            months: res.data.months || []
          });
        }
      });
    }, []);

    function goHome() {
      setStartCity("");
      setView("home");
    }

    function open(next, city) {
      setStartCity(city || "");
      setView(next);
    }

    var body = e(Cy.Home, { onPick: open });
    if (view === "tenant" && Cy.Tenant) {
      body = e(Cy.Tenant, {
        key: startCity || "all",
        cities: meta.cities,
        kinds: meta.kinds,
        months: meta.months,
        city: startCity,
        onHome: goHome
      });
    } else if (view === "landlord" && Cy.Landlord) {
      body = e(Cy.Landlord, {
        cities: meta.cities,
        kinds: meta.kinds,
        onHome: goHome
      });
    }

    return e(Shell, { view: view, onHome: goHome, onPick: open }, body);
  }

  ReactDOM.render(e(App), document.getElementById("root"));
})();
