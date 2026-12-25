// Drafts live only in this page. Polls may refresh evidence while the editor is open.
export function createTopicCriteriaDrafts($) {
  const fields = ["rename-name", "description", "aliases", "includes", "excludes"];
  const controls = () => fields.map(key => $("#living-topic-" + key));
  const drafts = new Map();
  let current;
  return {
    render(topic) {
      current = topic.id;
      const form = $("#living-topic-rename-form");
      form.oninput = () => drafts.set(current, controls().map(input => input.value));
      const values = drafts.get(current) ?? [topic.name, topic.description, (topic.aliases || []).join(", "),
        topic.includeCriteria, topic.excludeCriteria];
      controls().forEach((input, i) => {
        const value = values[i] ?? "";
        if (input.value !== value) input.value = value;
      });
    },
    onSaved(id) {
      const submitted = drafts.get(id);
      return () => {
        if (drafts.get(id) === submitted) drafts.delete(id);
      };
    },
  };
}
