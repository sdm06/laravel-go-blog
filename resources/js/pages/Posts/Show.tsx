import { Head, Link } from '@inertiajs/react';

type Post = { id: number; title: string; body: string; created_at: string; user?: { id: number; name: string } };

export default function Show({ post }: { post: Post }) {
    return (
        <div className="mx-auto min-h-screen max-w-3xl bg-white px-6 py-10 text-[#1b1b18]">
            <Head title={post.title} />
            <Link href="/posts" className="text-sm text-[#706f6c] underline underline-offset-4">
                ← Back to posts
            </Link>
            <article className="mt-6">
                <h1 className="text-3xl font-medium">{post.title}</h1>
                <p className="mt-2 text-sm text-[#706f6c]">
                    by {post.user?.name ?? 'Unknown'} · {new Date(post.created_at).toLocaleString()}
                </p>
                <div className="mt-8 whitespace-pre-wrap text-[16px] leading-8 text-[#3f3f3a]">{post.body}</div>
            </article>
        </div>
    );
}
