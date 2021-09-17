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

    React.useEffect(function () {
      var stop = false;
      function load() {
        Cy.api("/api/board").then(function (res) {
          if (!stop && res.ok) {
            setBoard(res.data.cities || []);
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
      }))
    );
  };
})();
