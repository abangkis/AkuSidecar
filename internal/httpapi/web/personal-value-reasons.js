export function reasons(document) {
  return (container, event, submit) => {
    const note = document.createElement("textarea");
    note.maxLength = 500;
    note.setAttribute("aria-label", "Optional reason");
    note.placeholder = "Add a private note";
    note.maxLength = 2048;
    note.value = event.note || "";
    const choices = event.value === "not-useful"
      ? ["Already knew this", "Too promotional", "Too superficial", "Wrong timing", "Not relevant"]
      : ["Useful for a project", "New perspective"];
    for (const label of [...choices, "Save note"]) {
      const button = document.createElement("button");
      button.type = "button";
      button.textContent = label;
      button.setAttribute("aria-pressed", String(event.reason === label));
      button.onclick = () => submit({ ...event, action: "refine",
        reason: label === "Save note" ? event.reason : label, note: note.value.trim() });
      container.append(button);
    }
    container.append(note);
    return note;
  };
}
