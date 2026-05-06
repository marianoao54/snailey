import React from 'react';

async function getEvents() {
  try {
    const res = await fetch(`${process.env.NEXT_PUBLIC_API_URL || 'http://localhost:8080'}/v1/events`, {
      next: { revalidate: 60 },
    });
    if (!res.ok) return [];
    return await res.json();
  } catch (error) {
    return [];
  }
}

export default async function Home() {
  const events = await getEvents();

  return (
    <div className="min-h-screen bg-black text-white p-8">
      <header className="mb-12 text-center">
        <h1 className="text-4xl font-bold text-[#C9A96E]">Snailey Walker</h1>
        <p className="text-xl text-gray-400 mt-2">Bienvenido a nuestro exclusivo club</p>
      </header>

      <main className="max-w-4xl mx-auto">
        <section>
          <h2 className="text-2xl font-bold mb-6 border-b border-gray-800 pb-2">Próximos Eventos</h2>
          
          {events.length === 0 ? (
            <p className="text-gray-500">No hay eventos próximos.</p>
          ) : (
            <div className="grid gap-6 md:grid-cols-2">
              {events.map((ev: any) => (
                <div key={ev.id} className="bg-zinc-900 border border-zinc-800 rounded-xl overflow-hidden hover:border-[#C9A96E] transition-colors">
                  <div className="h-48 bg-zinc-800 bg-cover bg-center" style={{ backgroundImage: `url(${ev.image_url})` }}></div>
                  <div className="p-4">
                    <h3 className="text-xl font-bold text-[#C9A96E]">{ev.title}</h3>
                    <p className="text-sm text-gray-400 mt-1">{new Date(ev.date).toLocaleDateString('es-AR', { weekday: 'long', year: 'numeric', month: 'long', day: 'numeric' })}</p>
                    <p className="mt-3 text-gray-300 line-clamp-3">{ev.description}</p>
                  </div>
                </div>
              ))}
            </div>
          )}
        </section>
      </main>
    </div>
  );
}
