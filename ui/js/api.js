(function () {
  var Cy = window.Cy = window.Cy || {};

  Cy.api = function (url, options) {
    return fetch(url, options).then(function (response) {
      return response.json().then(function (data) {
        return { ok: response.ok, data: data };
      }, function () {
        return { ok: false, data: { error: "bad response" } };
      });
    }, function () {
      return { ok: false, data: { error: "network" } };
    });
  };

  Cy.post = function (url, body) {
    return Cy.api(url, {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify(body)
    });
  };

  Cy.readProfile = function (key) {
    try {
      var raw = localStorage.getItem(key);
      return raw ? JSON.parse(raw) : null;
    } catch (err) {
      return null;
    }
  };

  Cy.writeProfile = function (key, value) {
    localStorage.setItem(key, JSON.stringify(value));
  };

  Cy.money = function (value) {
    return String(value || 0) + " EUR";
  };

  Cy.wash = function (city) {
    return "wash wash-" + String(city || "").toLowerCase();
  };

  Cy.floorLabel = function (floor) {
    if (!floor) {
      return "Ground";
    }
    return "Floor " + floor;
  };

  Cy.words = {
    pending: "Pending",
    accepted: "Accepted",
    declined: "Declined",
    withdrawn: "Withdrawn"
  };
})();
