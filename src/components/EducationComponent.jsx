function EducationComponent() {
    return (
    <>
        <ol className="relative border-s border-gray-500">                  
            <li className="mb-8 ms-4">
                <div className="absolute w-3 h-1 bg-gray-500 rounded-full -start-1.5 border border-stone-50"/>
                <div className="flex flex-col gap-y-4">
                    <div className="flex flex-col gap-y-1">
                        <span className="block text-xs md:text-sm font-semibold">MEng Computer Science</span>
                        <p className="text-xs md:text-sm">
                            First Class (with Honours)
                        </p>
                    </div>
                    <div className="flex flex-col gap-y-1">
                        <p className="text-xs md:text-sm font-semibold">Fourth Year Thesis - Graph Neural Networks for Computational Pathology </p>
                        <p className="text-xs md:text-sm">
                            Reproduced the results from the 
                            &nbsp;<a href="https://www.sciencedirect.com/science/article/pii/S1361841522001335" target="_blank" rel="noopener noreferrer"><div className="text-blue-500 hover:text-blue-700 inline">SlideGraph</div><sup className="text-blue-500 hover:text-blue-700">+</sup></a>&nbsp;
                            paper which representes While Slide Images of breast cancer patients as graphs; enabling easier training and classification using Graph Neural Networks (GNNs).
                            Insipired by the 
                            &nbsp;<a href="https://www.science.org/stoken/author-tokens/ST-1550/full" target="_blank" rel="noopener noreferrer"><div className="text-blue-500 hover:text-blue-700 inline">GraphCast</div></a>&nbsp;
                            model, I tested a hypothesis by developing a rectangular multi-mesh and introduced it as a hierarchical layer in the SlideGraph<sup>+</sup> graph construction process.
                            This allowed for multi-regional message passing and improved the state of the art (SOTA) by 0.03 AUC-ROC.
                        </p>
                        <p className="text-xs md:text-sm">
                            Reproduced the results from the
                            &nbsp;<a href="https://www.sciencedirect.com/science/article/pii/S2666379123004032" target="_blank" rel="noopener noreferrer"><div className="text-blue-500 hover:text-blue-700 inline">MesoGraph</div></a>&nbsp;
                            paper which represents Tissue MicroArray cores images of mesothelioma cancer patients as cell-level graphs.
                            Tested a hypothesis by developed a novel learnable spatial-autocorrelation index to evaluate the effectiveness of the cellular ecosystem spatial organisation in classifying mesothelioma cancer.
                            The model was 0.05 AUC-ROC shy of the SOTA achieved using GNNs.
                        </p>
                        <p className="text-xs md:text-sm">
                            All experiments were conducted using PyTorch and PyTorch Geometric on the University of Warwick's SCRTP GPU cluster.
                            The experiment runs were synced to a Weights & Biases project for easy visual tracking and comparison of the results.
                        </p>
                    </div>
                    <div className="flex flex-col gap-y-1">
                        <p className="text-xs md:text-sm font-semibold">Third Year Thesis - Influence Maximisation in the De Groot Model of Social Networks</p>
                        <p className="text-xs md:text-sm">
                            Research problem aimed at finding k nodes that most affect the opinion of all agents in the network.
                            Proved this problem to be NP-hard in the
                            &nbsp;<a href="https://en.wikipedia.org/wiki/DeGroot_learning" target="_blank" rel="noopener noreferrer"><div className="text-blue-500 hover:text-blue-700 inline">De Groot</div></a>&nbsp;
                            model and further proved the influence function to be monotone and submodular.
                            This allowed for the use of the natural greedy hill-climbing algorithm, providing a (1-1/e)-approximation to the optimal solution.
                            I also proposed an enhancement to the algorithm that instead maximises the sum of convergent beleifs during the candidate selection process, instead of the number of influenced agents.
                            The algorithms were simulated on social networks generated using the Stochastic Block Model with varying re-wiring probabilities, using Python.
                            For highly random social networks, the enhanced greedy algorithm showed approximately a 20% improvement in the number of influenced agents over the original.                        </p>
                    </div>
                    <span className="block text-sm md:text-base font-semibold">University of Warwick</span>
                </div>
                <time className="text-xs md:text-sm font-normal leading-none text-gray-500">September 2020 - June 2024  </time>
                <div className="absolute w-3 h-3 bg-purple-800 rounded-full mt-1.5 -start-1.5 border border-stone-50"/>
            </li>
            <li className="ms-4">
                <span className="block text-xs md:text-sm font-semibold mb-2">A-levels</span>
                <p className="text-xs md:text-sm mb-2">
                    Mathematics A*<br />
                    Further Mathematics A*<br />
                    Computer Science A<br />
                    Physics A
                </p>
                <p className="text-xs md:text-sm mb-4"> 
                    Volunteered to tutor Year 12 A-level Mathematics students at Glenthorne High School during my final year.
                    I also received annual awards in Further Mathematics and Computer Science.
                </p>
                <span className="block text-sm md:text-base font-semibold">Glenthorne High School</span>
                <time className="text-xs md:text-sm font-normal leading-none text-gray-500">September 2018 - July 2020</time>
                <div className="absolute w-3 h-3 bg-green-700 rounded-full -start-1.5 border border-stone-50"/>
            </li>
        </ol>
    </>
    );
}

export default EducationComponent;