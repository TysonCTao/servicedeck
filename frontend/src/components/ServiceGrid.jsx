import ServiceCard from "./ServiceCard";

export default function ServiceGrid({
  services,
  metrics,
  selectedServiceId,
  pendingServiceId,
  onOpenDetails,
  onToggleStatus,
  onTogglePinned,
  onRefreshStatus,
}) {
  if (!services.length) return null;

  return (
    <div className="service-grid">
      {services.map((service) => (
        <ServiceCard
          key={service.id}
          service={service}
          metrics={metrics?.[service.id] || null}
          busy={pendingServiceId === service.id}
          selected={selectedServiceId === service.id}
          onOpenDetails={onOpenDetails}
          onToggleStatus={onToggleStatus}
          onTogglePinned={onTogglePinned}
          onRefreshStatus={onRefreshStatus}
        />
      ))}
    </div>
  );
}
