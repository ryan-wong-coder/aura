type SectionHeaderProps = {
  title: string;
  description: string;
};

export function SectionHeader({ title, description }: SectionHeaderProps) {
  return (
    <div className="aura-section-header">
      <h2>{title}</h2>
      <p>{description}</p>
    </div>
  );
}
