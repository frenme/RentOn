(function () {
  var e = React.createElement;
  var Cy = window.Cy;

  Cy.Banner = function (props) {
    if (!props.text) {
      return null;
    }
    return e("p", { className: "err", role: "alert" }, props.text);
  };

  Cy.Field = function (props) {
    return e("label", { className: "field" },
      e("span", null, props.label),
      props.children
    );
  };

  Cy.options = function (rows, blank) {
    var items = blank ? [e("option", { key: "any", value: "" }, blank)] : [];
    return items.concat((rows || []).map(function (item) {
      return e("option", { key: String(item), value: String(item) }, String(item));
    }));
  };

  function facts(item) {
    var bits = [item.city, item.street, (item.rooms || 0) + " rooms", Cy.floorLabel(item.floor)];
    if (item.furnished) {
      bits.push("Furnished");
    }
    if (item.landlordName) {
      bits.push(item.landlordName);
    }
    return bits.filter(Boolean).join(" · ");
  }

  Cy.Card = function (props) {
    var item = props.item;
    return e("article", { className: props.saved ? "card saved" : "card" },
      e("div", { className: Cy.wash(item.city) },
        e("em", null, item.kind || "Flat"),
        e("strong", { className: "rent" }, Cy.money(item.rent))
      ),
      e("div", { className: "body" },
        e("h3", null, item.title),
        e("p", { className: "meta" }, facts(item)),
        item.about ? e("p", { className: "meta" }, item.about) : null,
        props.extra || null
      )
    );
  };
})();
