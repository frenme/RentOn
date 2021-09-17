(function () {
  var e = React.createElement;
  var Cy = window.Cy;

  function order(rows) {
    var first = [];
    var rest = [];
    (rows || []).forEach(function (row) {
      if (row.city === "Limassol") {
        first.push(row);
      } else {
        rest.push(row);
      }
    });
    return first.concat(rest);
  }

  Cy.Home = function (props) {
    var boardState = React.useState([]);
    var board = boardState[0];
    var setBoard = boardState[1];
    var listState = React.useState([]);
    var listings = listState[0];
    var setListings = listState[1];

    React.useEffect(function () {
      var stop = false;
      function load() {
        Cy.api("/api/board").then(function (res) {
          if (!stop && res.ok) {
            setBoard(res.data.cities || []);
          }
        });
        Cy.api("/api/listings").then(function (res) {
          if (!stop && res.ok) {
            setListings(res.data.listings || []);
          }
        });
      }
      load();
      var timer = setInterval(load, 2000);
      return function () {
        stop = true;
        clearInterval(timer);
      };
    }, []);

    return e("div", null,
      e("section", { className: "hero" },
        e("h1", null, "A flat in Cyprus."),
        e("p", { className: "lede" }, "Look through the cities. Ask the landlord. Nothing on this page takes a payment.")
      ),
      e("div", { className: "cities" }, order(board).map(function (row) {
        return e("button", {
          type: "button",
          key: row.city,
          className: "city " + Cy.wash(row.city),
          onClick: function () { props.onPick("tenant", row.city); }
        },
          e("small", null, (row.listings || 0) + (row.listings === 1 ? " flat" : " flats")),
          e("span", null,
            e("b", null, row.city),
            e("span", null, row.note)
          )
        );
      })),
      listings.filter(function (item) { return !item.taken; }).slice(0, 4).length ? e("section", { className: "latest" },
        e("h2", null, "Open flats"),
        e("div", { className: "cards" }, listings.filter(function (item) { return !item.taken; }).slice(0, 4).map(function (item) {
          return e(Cy.Card, {
            key: item.id,
            item: item,
            extra: e("div", { className: "row" },
              e("button", {
                type: "button",
                className: "btn small",
                onClick: function () { props.onPick("tenant", item.city); }
              }, "Look in " + item.city)
            )
          });
        }))
      ) : null
    );
  };
})();
