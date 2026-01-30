interface HeaderProps {
	title?: string;
	subtitle?: string;
}

export default function Header({
	title = "4910 Cloud Computing",
	subtitle = "Jomikael Ruiz",
}: HeaderProps) {
	return (
		<header className="bg-linear-to-r from-green-700 to-green-600 text-white py-8 border-b-4 border-yellow-500 shadow-lg">
			<div className="max-w-7xl mx-auto px-4">
				<h1 className="text-4xl font-bold mb-2">{title}</h1>
				<p className="text-green-100">{subtitle}</p>
			</div>
		</header>
	);
}
