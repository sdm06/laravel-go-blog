import { Form, Head, Link, usePage } from '@inertiajs/react';

type User = { id: number; name: string; email: string } | null;
type Post = { id: number; title: string; body: string; created_at: string; user?: { id: number; name: string } };

export default function Index({ posts }: { posts: Post[] }) {
    const { props } = usePage<{ auth: { user: User }; name: string }>();
    const user = props.auth?.user;

    return (
        <div className="mx-auto min-h-screen max-w-3xl bg-white px-6 py-10 text-[#1b1b18]">
            <Head title="Posts" />
            <header className="mb-8 flex items-center justify-between gap-4 border-b border-[#e3e3e0] pb-4">
                <div>
                    <p className="text-sm text-[#706f6c]">{props.name}</p>
                    <h1 className="text-2xl font-medium">Posts</h1>
                </div>
                <nav className="flex items-center gap-3 text-sm">
                    {user ? (
                        <>
                            <span className="text-[#706f6c]">Hi, {user.name}</span>
                            <Form method="post" action="/logout">
                                <button className="rounded border border-[#e3e3e0] px-3 py-1.5 hover:bg-[#f7f7f5]">
                                    Log out
                                </button>
                            </Form>
                        </>
                    ) : (
                        <>
                            <Link className="underline underline-offset-4" href="/login">
                                Log in
                            </Link>
                            <Link className="rounded bg-[#1b1b18] px-3 py-1.5 text-white" href="/register">
                                Register
                            </Link>
                        </>
                    )}
                </nav>
            </header>

            {user && (
                <section className="mb-10 rounded-lg border border-[#e3e3e0] p-5">
                    <h2 className="mb-4 font-medium">Write a post</h2>
                    <Form method="post" action="/posts" className="space-y-4">
                        {({ errors, processing }) => (
                            <>
                                <div>
                                    <label className="mb-1 block text-sm">Title</label>
                                    <input name="title" className="w-full rounded border border-[#d9d9d6] px-3 py-2" />
                                    {errors.title && <p className="mt-1 text-sm text-red-600">{errors.title}</p>}
                                </div>
                                <div>
                                    <label className="mb-1 block text-sm">Body</label>
                                    <textarea
                                        name="body"
                                        rows={4}
                                        className="w-full rounded border border-[#d9d9d6] px-3 py-2"
                                    />
                                    {errors.body && <p className="mt-1 text-sm text-red-600">{errors.body}</p>}
                                </div>
                                <button
                                    disabled={processing}
                                    className="rounded bg-[#f53003] px-4 py-2 text-sm font-medium text-white disabled:opacity-60"
                                >
                                    Publish post
                                </button>
                            </>
                        )}
                    </Form>
                </section>
            )}

            <section className="space-y-4">
                {posts.length === 0 && (
                    <p className="text-[#706f6c]">
                        No posts yet. {user ? 'Write the first one.' : 'Log in to write one.'}
                    </p>
                )}
                {posts.map((post) => (
                    <article key={post.id} className="rounded-lg border border-[#e3e3e0] p-5">
                        <Link href={`/posts/${post.id}`} className="text-lg font-medium hover:underline">
                            {post.title}
                        </Link>
                        <p className="mt-1 text-sm text-[#706f6c]">
                            by {post.user?.name ?? 'Unknown'} · {new Date(post.created_at).toLocaleString()}
                        </p>
                        <p className="mt-3 whitespace-pre-wrap text-[15px] leading-7 text-[#3f3f3a]">{post.body}</p>
                    </article>
                ))}
            </section>
        </div>
    );
}
